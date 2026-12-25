// SPDX-FileCopyrightText: Copyright © 2026 Ross Smith II <ross@smithii.com>
// SPDX-License-Identifier: MIT

//go:build (linux || solaris) && !tinygo

package compat

import (
	"time"

	"golang.org/x/sys/unix"
)

func accessModTimes(atime, mtime time.Time) ([2]unix.Timespec, error) {
	var (
		err error
		ts  [2]unix.Timespec
	)

	for index, stamp := range []time.Time{atime, mtime} {
		if stamp.IsZero() {
			ts[index].Nsec = unix.UTIME_OMIT

			continue
		}

		ts[index], err = unix.TimeToTimespec(stamp)
		if err != nil {
			return ts, err
		}
	}

	return ts, nil
}
