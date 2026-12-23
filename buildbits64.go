// SPDX-FileCopyrightText: Copyright © 2025 Ross Smith II <ross@smithii.com>
// SPDX-License-Identifier: MIT

//go:build !(386 || arm || mips || mipsle || (wasip1 && tinygo))

package compat

// BuildBits returns the number of CPU bits for the build target.
// For 386, arm, mips, and mipsle, it's 32. For all other targets, it's 64.
//
// Deprecated: Use strconv.IntSize instead.`
//
// This function will be removed in a future release.
func BuildBits() int {
	return 64 //nolint:mnd
}
