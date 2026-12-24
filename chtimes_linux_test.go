// SPDX-FileCopyrightText: Copyright © 2026 Ross Smith II <ross@smithii.com>
// SPDX-License-Identifier: MIT

//go:build linux && !tinygo

package compat_test

import (
	"encoding/binary"
	"errors"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/rasa/compat"
)

func TestBirthAttribute(t *testing.T) {
	for _, tc := range []struct {
		magic int64
		name  string
		order binary.ByteOrder
	}{
		{unix.CIFS_SUPER_MAGIC, "user.cifs.creationtime", binary.NativeEndian},
		{unix.CIFS_SUPER_MAGIC - (1 << 32), "user.cifs.creationtime", binary.NativeEndian},
		{unix.SMB2_SUPER_MAGIC, "user.cifs.creationtime", binary.NativeEndian},
		{unix.FUSE_SUPER_MAGIC, "system.ntfs_crtime", binary.NativeEndian},
	} {
		name, buf, err := compat.BirthAttribute(tc.magic, time.Unix(0, 199))
		if err != nil || name != tc.name || len(buf) != 8 || tc.order.Uint64(buf) != 116444736000000001 {
			t.Errorf("magic %#x: got %q %x, %v", tc.magic, name, buf, err)
		}
	}

	if _, _, err := compat.BirthAttribute(unix.EXT4_SUPER_MAGIC, time.Now()); !errors.Is(err, errors.ErrUnsupported) {
		t.Fatal(err)
	}

	if _, _, err := compat.BirthAttribute(unix.CIFS_SUPER_MAGIC, time.Unix(-11644473600, 0)); !errors.Is(err, unix.ERANGE) {
		t.Fatal(err)
	}
}

// Run with TMPDIR on CIFS or NTFS-3G to exercise the filesystem driver.
func TestLinuxBirthTime(t *testing.T) {
	name := t.TempDir()

	var fs unix.Statfs_t
	if err := unix.Statfs(name, &fs); err != nil {
		t.Fatal(err)
	}

	b := time.Unix(1600000000, 0)

	attr, want, err := compat.BirthAttribute(compat.StatfsMagic(fs), b)
	if errors.Is(err, errors.ErrUnsupported) {
		t.Skip("requires CIFS or NTFS-3G")
	}

	if err != nil {
		t.Fatal(err)
	}

	var got [8]byte

	_, err = unix.Getxattr(name, attr, got[:])
	if errors.Is(err, unix.ENODATA) || errors.Is(err, unix.EOPNOTSUPP) {
		t.Skip("creation attribute unavailable")
	}

	if err != nil {
		t.Fatal(err)
	}

	if err := compat.Chtimes(name, time.Time{}, time.Time{}, compat.WithBTime(b)); err != nil {
		t.Fatal(err)
	}

	if n, err := unix.Getxattr(name, attr, got[:]); err != nil || n != 8 || got != [8]byte(want) {
		t.Fatalf("got %x, want %x, error %v", got, want, err)
	}
}
