// SPDX-FileCopyrightText: Copyright © 2026 Ross Smith II <ross@smithii.com>
// SPDX-License-Identifier: MIT

//go:build solaris && !tinygo

package compat

import (
	"encoding/binary"
	"errors"
	"io"

	"golang.org/x/sys/unix"
)

const (
	supportsBTimeSetting = true
	supportsCTimeSetting = false
)

func setFileTimes(name string, times FileTimes) error {
	fd, err := unix.Open(name, unix.O_RDONLY|unix.O_NONBLOCK|unix.O_NOCTTY|unix.O_CLOEXEC, 0)
	if err != nil {
		return err
	}
	defer unix.Close(fd) //nolint:errcheck
	// Only open the existing system attribute view. Never create an attribute.
	view, err := unix.Openat(fd, "SUNWattr_rw", unix.O_XATTR|unix.O_WRONLY|unix.O_CLOEXEC, 0)
	if err == unix.ENOENT || err == unix.ENOTSUP {
		return errors.ErrUnsupported
	}
	if err != nil {
		return err
	}
	defer unix.Close(view) //nolint:errcheck
	// SUNWattr_rw accepts an XDR-encoded nvlist. See illumos
	// usr/src/uts/common/fs/xattr.c and usr/src/common/nvpair/nvpair.c.
	// One crtime pair holds a uint64 array of seconds and nanoseconds.
	var buf [68]byte
	buf[0], buf[1] = 1, 1 // NV_ENCODE_XDR, little-endian host
	put := binary.BigEndian.PutUint32
	put(buf[8:], 1)   // NV_UNIQUE_NAME
	put(buf[12:], 48) // encoded pair size
	put(buf[16:], 40) // decoded pair size
	put(buf[20:], 6)
	copy(buf[24:], "crtime")
	put(buf[32:], 16) // DATA_TYPE_UINT64_ARRAY
	put(buf[36:], 2)  // element count
	put(buf[40:], 2)  // XDR array length
	binary.BigEndian.PutUint64(buf[44:], uint64(times.BTime.Unix()))
	binary.BigEndian.PutUint64(buf[52:], uint64(times.BTime.Nanosecond()))
	// Two zero lengths terminate the list.
	ts, err := accessModTimes(times.ATime, times.MTime)
	if err != nil {
		return err
	}
	n, err := unix.Write(view, buf[:])
	if err == unix.ENOTSUP {
		return errors.ErrUnsupported
	}
	if err != nil {
		return err
	}
	if n != len(buf) {
		return io.ErrShortWrite
	}
	if times.ATime.IsZero() && times.MTime.IsZero() {
		return nil
	}
	return unix.UtimesNanoAt(unix.AT_FDCWD, name, ts[:], 0)
}
