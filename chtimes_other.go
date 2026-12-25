// SPDX-FileCopyrightText: Copyright © 2026 Ross Smith II <ross@smithii.com>
// SPDX-License-Identifier: MIT

//go:build !windows && (tinygo || (!darwin && !linux && !freebsd && !netbsd && !solaris))

package compat

import "errors"

const (
	supportsBTimeSetting = false
	supportsCTimeSetting = false
)

func setFileTimes(_ string, _ FileTimes) error {
	return errors.ErrUnsupported
}
