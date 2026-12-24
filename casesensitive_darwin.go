// SPDX-FileCopyrightText: Copyright © 2026 Ross Smith II <ross@smithii.com>
// SPDX-License-Identifier: MIT

//go:build darwin && !tinygo

package compat

import "golang.org/x/sys/unix"

// https://github.com/apple-oss-distributions/xnu/blob/main/bsd/sys/unistd.h
const _PC_CASE_SENSITIVE = 11

func isCaseSensitive(name string) (bool, bool) {
	n, err := unix.Pathconf(name, _PC_CASE_SENSITIVE)
	if err != nil {
		return false, false
	}

	switch n {
	case 0:
		return false, true
	case 1:
		return true, true
	}

	return false, false
}
