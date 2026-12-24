// SPDX-FileCopyrightText: Copyright © 2026 Ross Smith II <ross@smithii.com>
// SPDX-License-Identifier: MIT

//go:build (freebsd || netbsd) && !tinygo

package compat

import (
	"errors"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

const (
	supportsBTimeSetting = true
	supportsCTimeSetting = false
)

// Both kernels lower birth time when mtime is set earlier than birth time.
// Use one descriptor so restoring mtime cannot affect a replacement file.
func setFileTimes(name string, times FileTimes) error {
	fd, err := unix.Open(name, unix.O_RDONLY|unix.O_NONBLOCK|unix.O_NOCTTY|unix.O_CLOEXEC, 0)
	if err != nil {
		return err
	}
	defer unix.Close(fd) //nolint:errcheck
	var st syscall.Stat_t
	if err := syscall.Fstat(fd, &st); err != nil {
		return err
	}
	birth := time.Unix(st.Birthtimespec.Unix())
	if times.MTime.IsZero() {
		times.MTime = time.Unix(st.Mtimespec.Unix())
	}
	if times.ATime.IsZero() {
		times.ATime = time.Unix(st.Atimespec.Unix())
	}
	if times.BTime.After(birth) || times.BTime.After(times.MTime) {
		return errors.ErrUnsupported
	}
	a, err := unix.TimeToTimespec(times.ATime)
	if err != nil {
		return err
	}
	m, err := unix.TimeToTimespec(times.MTime)
	if err != nil {
		return err
	}
	set := func(mod unix.Timespec) error {
		ts := [2]unix.Timespec{a, mod}
		_, _, errno := unix.Syscall(unix.SYS_FUTIMENS, uintptr(fd), uintptr(unsafe.Pointer(&ts)), 0)
		if errno != 0 {
			return errno
		}
		return nil
	}
	if times.BTime.Before(birth) {
		b, err := unix.TimeToTimespec(times.BTime)
		if err != nil {
			return err
		}
		if err := set(b); err != nil {
			return err
		}
	}
	if err := set(m); err != nil {
		return err
	}
	if err := syscall.Fstat(fd, &st); err != nil {
		return err
	}
	if !time.Unix(st.Birthtimespec.Unix()).Equal(times.BTime) {
		return errors.ErrUnsupported
	}
	return nil
}
