// SPDX-FileCopyrightText: Copyright © 2026 Ross Smith II <ross@smithii.com>
// SPDX-License-Identifier: MIT

//go:build windows || (linux && !tinygo)

package compat

import "time"

const (
	ntEpochOffsetSeconds = 11644473600
	ntTickNanoseconds    = 100
	ntTicksPerSecond     = 1000000000 / ntTickNanoseconds
)

// NT file times count 100 ns ticks since 1601. Windows reserves zero for unchanged fields.
func fileTimeTicks(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}

	return (t.Unix()+ntEpochOffsetSeconds)*ntTicksPerSecond + int64(t.Nanosecond()/ntTickNanoseconds)
}
