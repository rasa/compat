// SPDX-FileCopyrightText: Copyright © 2026 Ross Smith II <ross@smithii.com>
// SPDX-License-Identifier: MIT

//go:build solaris && !tinygo

package compat

import "golang.org/x/sys/unix"

// https://github.com/illumos/illumos-gate/blob/master/usr/src/uts/common/sys/unistd.h
const (
	_PC_CASE_BEHAVIOR = 22
	_CASE_SENSITIVE   = 0x1
	_CASE_INSENSITIVE = 0x2
)

func isCaseSensitive(name string) (bool, bool) {
	n, err := unix.Pathconf(name, _PC_CASE_BEHAVIOR)
	if err != nil {
		return false, false
	}

	switch n {
	case _CASE_SENSITIVE:
		return true, true
	case _CASE_INSENSITIVE:
		return false, true
	}

	// Probe if the filesystem supports mixed case behavior.
	return false, false
}
