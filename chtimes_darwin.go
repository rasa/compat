// SPDX-FileCopyrightText: Copyright © 2026 Ross Smith II <ross@smithii.com>
// SPDX-License-Identifier: MIT

//go:build darwin && !tinygo

package compat

import (
	"encoding/binary"
	"time"

	"golang.org/x/sys/unix"
)

const (
	supportsBTimeSetting = true
	supportsCTimeSetting = false
)

func setFileTimes(name string, times FileTimes) error {
	// setattrlist expects packed timespecs in attribute bitmap order.
	attrs := unix.Attrlist{Bitmapcount: unix.ATTR_BIT_MAP_COUNT}
	buf := make([]byte, 0, 48)
	appendTime := func(flag uint32, t time.Time) {
		if t.IsZero() {
			return
		}
		attrs.Commonattr |= flag
		buf = binary.NativeEndian.AppendUint64(buf, uint64(t.Unix()))
		buf = binary.NativeEndian.AppendUint64(buf, uint64(t.Nanosecond()))
	}
	appendTime(unix.ATTR_CMN_CRTIME, times.BTime)
	appendTime(unix.ATTR_CMN_MODTIME, times.MTime)
	appendTime(unix.ATTR_CMN_ACCTIME, times.ATime)
	return unix.Setattrlist(name, &attrs, buf, 0)
}
