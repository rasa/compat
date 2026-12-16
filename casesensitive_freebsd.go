// SPDX-FileCopyrightText: Copyright © 2026 Ross Smith II <ross@smithii.com>
// SPDX-License-Identifier: MIT

//go:build freebsd && !tinygo

package compat

import "golang.org/x/sys/unix"

// https://cgit.freebsd.org/src/commit/?id=fdd30e0670d1e7f329042a312aa01d6623f68567
const _PC_CASE_INSENSITIVE = 70

func isCaseSensitive(name string) (bool, bool) {
	n, err := unix.Pathconf(name, _PC_CASE_INSENSITIVE)
	if err != nil {
		return false, false
	}

	switch n {
	case 0:
		return true, true
	case 1:
		return false, true
	}

	return false, false
}
