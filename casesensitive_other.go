// SPDX-FileCopyrightText: Copyright © 2026 Ross Smith II <ross@smithii.com>
// SPDX-License-Identifier: MIT

//go:build tinygo || (!darwin && !freebsd && !linux && !solaris && !windows)

package compat

func isCaseSensitive(_ string) (bool, bool) {
	return false, false
}
