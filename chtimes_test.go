// SPDX-FileCopyrightText: Copyright © 2026 Ross Smith II <ross@smithii.com>
// SPDX-License-Identifier: MIT

package compat_test

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/rasa/compat"
)

func TestChtimesSupport(t *testing.T) {
	windows := runtime.GOOS == "windows"
	birth := windows

	switch runtime.GOOS {
	case "android", "darwin", "freebsd", "illumos", "ios", "linux", "netbsd", "solaris":
		birth = !compat.IsTinygo
	}

	if got := compat.SupportsBTimeSetting(); got != birth {
		t.Errorf("SupportsBTimeSetting() = %v, want %v", got, birth)
	}

	if got := compat.SupportsCTimeSetting(); got != windows {
		t.Errorf("SupportsCTimeSetting() = %v, want %v", got, windows)
	}
}

func checkFileTimes(t *testing.T, name string, atime, mtime, btime, ctime time.Time) {
	t.Helper()

	fi, err := compat.Stat(name)
	if err != nil {
		t.Fatal(err)
	}

	if compat.SupportsATimeSetting() && compat.SupportsATime() && !fi.ATime().Equal(atime) {
		t.Errorf("atime = %v, want %v", fi.ATime(), atime)
	}

	if !fi.ModTime().Equal(mtime) {
		t.Errorf("mtime = %v, want %v", fi.ModTime(), mtime)
	}

	if !btime.IsZero() && !fi.BTime().Equal(btime) {
		t.Errorf("birth time = %v, want %v", fi.BTime(), btime)
	}

	if !ctime.IsZero() && !fi.CTime().Equal(ctime) {
		t.Errorf("change time = %v, want %v", fi.CTime(), ctime)
	}
}

func TestChtimes(t *testing.T) {
	if !compat.SupportsATimeSetting() {
		t.Skip("setting access time is unsupported")
	}

	name := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(name, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	b := time.Unix(1600000000, 0)
	a, m, c := b.Add(24*time.Hour), b.Add(48*time.Hour), b.Add(72*time.Hour)

	var zero time.Time

	if err := compat.Chtimes(name, a, m); err != nil {
		t.Fatal(err)
	}

	checkFileTimes(t, name, a, m, zero, zero)

	if err := compat.Chtimes(name, zero, b, compat.WithBTime(zero), compat.WithCTime(zero)); err != nil {
		t.Fatal(err)
	}

	checkFileTimes(t, name, a, b, zero, zero)

	unsupported := func(opts ...compat.Option) {
		t.Helper()

		err := compat.Chtimes(name, m, c, opts...)

		var pe *os.PathError
		if !errors.Is(err, errors.ErrUnsupported) || !errors.As(err, &pe) || pe.Path != name {
			t.Fatalf("unexpected error: %v", err)
		}

		checkFileTimes(t, name, a, b, zero, zero)
	}
	if !compat.SupportsCTimeSetting() {
		unsupported(compat.WithCTime(c))
		unsupported(compat.WithBTime(b), compat.WithCTime(c))
	}

	switch runtime.GOOS {
	case "freebsd", "netbsd":
		earlier := b.Add(-24 * time.Hour)

		unsupported(compat.WithBTime(c))

		if err := compat.Chtimes(name, zero, zero, compat.WithBTime(earlier)); err != nil {
			t.Fatal(err)
		}

		checkFileTimes(t, name, a, b, earlier, zero)
	case "linux", "android", "solaris", "illumos":
		err := compat.Chtimes(name, a, m, compat.WithBTime(b))
		switch {
		case errors.Is(err, errors.ErrUnsupported):
			checkFileTimes(t, name, a, b, zero, zero)
		case err != nil:
			t.Fatal(err)
		default:
			checkFileTimes(t, name, a, m, zero, zero)
		}
	case "windows", "darwin", "ios":
		if err := compat.Chtimes(name, a, m, compat.WithBTime(b)); err != nil {
			t.Fatal(err)
		}

		checkFileTimes(t, name, a, m, b, zero)
	default:
		unsupported(compat.WithBTime(b))
	}

	if compat.SupportsCTimeSetting() {
		checkCTimeUpdates(t, name, a, m, b, c)
	}
}

func checkCTimeUpdates(t *testing.T, name string, a, m, b, c time.Time) {
	t.Helper()

	var zero time.Time

	if err := compat.Chtimes(name, zero, zero, compat.WithCTime(c)); err != nil {
		t.Fatal(err)
	}

	checkFileTimes(t, name, a, m, b, c)

	if err := compat.Chtimes(name, m, a, compat.WithBTime(b), compat.WithCTime(c)); err != nil {
		t.Fatal(err)
	}

	checkFileTimes(t, name, m, a, b, c)
}

func TestFileTimesFrom(t *testing.T) {
	info, err := compat.Stat(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	if !info.MTime().Equal(info.ModTime()) {
		t.Fatal("MTime differs from ModTime")
	}

	got := compat.FileTimesFrom(info)

	want := compat.FileTimes{
		ATime: info.ATime(), BTime: info.BTime(), CTime: info.CTime(), MTime: info.ModTime(),
	}
	if got != want {
		t.Fatalf("FileTimesFrom = %+v, want %+v", got, want)
	}
}

func TestSetFileTimes(t *testing.T) {
	if !compat.SupportsATimeSetting() {
		t.Skip("setting access time is unsupported")
	}

	name := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(name, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	a := time.Unix(1600000000, 0)

	m := a.Add(24 * time.Hour)
	if err := compat.Chtimes(name, a, a); err != nil {
		t.Fatal(err)
	}

	if !compat.SupportsCTimeSetting() {
		compat.SetOptions(compat.WithCTime(a))
		defer compat.SetOptions(compat.WithCTime(time.Time{}))

		if err := compat.Chtimes(name, m, m); !errors.Is(err, errors.ErrUnsupported) {
			t.Fatalf("global WithCTime: %v", err)
		}
	}

	if err := compat.SetFileTimes(name, compat.FileTimes{MTime: m}); err != nil {
		t.Fatal(err)
	}

	info, err := compat.Stat(name)
	if err != nil {
		t.Fatal(err)
	}

	if !info.MTime().Equal(m) {
		t.Errorf("MTime = %v, want %v", info.MTime(), m)
	}

	if compat.SupportsATime() && !info.ATime().Equal(a) {
		t.Errorf("ATime = %v, want %v", info.ATime(), a)
	}
}
