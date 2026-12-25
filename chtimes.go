// SPDX-FileCopyrightText: Copyright © 2026 Ross Smith II <ross@smithii.com>
// SPDX-License-Identifier: MIT

package compat

import (
	"errors"
	"os"
	"time"
)

// FileTimes holds file timestamps. A zero value skips that field in [SetFileTimes].
type FileTimes struct {
	ATime time.Time // Last access
	BTime time.Time // Birth (creation)
	CTime time.Time // Last metadata change
	MTime time.Time // Last modification
}

// FileTimesFrom copies all timestamps reported by info, including those the
// destination may not support setting. Clear any unwanted fields before use.
func FileTimesFrom(info FileInfo) FileTimes {
	return FileTimes{ATime: info.ATime(), BTime: info.BTime(), CTime: info.CTime(), MTime: info.MTime()}
}

// Chtimes changes access and modification times in the same order as [os.Chtimes].
// Use [WithBTime] and [WithCTime] to request additional timestamps.
// See [SetFileTimes] for zero values and platform restrictions.
func Chtimes(name string, atime, mtime time.Time, opts ...Option) error {
	o := buildOptions(opts...)

	return SetFileTimes(name, FileTimes{ATime: atime, BTime: o.btime, CTime: o.ctime, MTime: mtime})
}

// SetFileTimes sets only the nonzero timestamps in times, ignoring global
// options. The filesystem may still update CTime implicitly or round timestamps.
//
// BTime can be set on Windows, Darwin, Linux CIFS and NTFS-3G mounts,
// and Solaris and illumos filesystems with writable creation attributes.
// On FreeBSD and NetBSD it must be no later than both the existing BTime
// and the final MTime. Explicit CTime updates require Windows.
//
// Unsupported requests return a *os.PathError wrapping errors.ErrUnsupported.
// Unix updates can require multiple writes, so an error may leave partial changes.
func SetFileTimes(name string, times FileTimes) error {
	if times.BTime.IsZero() && times.CTime.IsZero() {
		return os.Chtimes(name, times.ATime, times.MTime)
	}

	if !times.CTime.IsZero() && !SupportsCTimeSetting() || !times.BTime.IsZero() && !SupportsBTimeSetting() {
		return &os.PathError{Op: "chtimes", Path: name, Err: errors.ErrUnsupported}
	}

	err := setFileTimes(name, times)
	if err != nil {
		return &os.PathError{Op: "chtimes", Path: name, Err: err}
	}

	return nil
}
