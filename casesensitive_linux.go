// SPDX-FileCopyrightText: Copyright © 2026 Ross Smith II <ross@smithii.com>
// SPDX-License-Identifier: MIT

//go:build linux && !tinygo

package compat

import (
	"os"

	"golang.org/x/sys/unix"
)

// https://github.com/torvalds/linux/blob/master/include/uapi/linux/fs.h
const _FS_CASEFOLD_FL = 0x40000000

func isCaseSensitive(name string) (bool, bool) {
	fp, err := os.Open(name)
	if err != nil {
		return false, false
	}
	defer fp.Close() //nolint:errcheck

	fd := int(fp.Fd())

	flags, err := unix.IoctlGetUint32(fd, unix.FS_IOC_GETFLAGS)
	if err != nil {
		return false, false
	}

	if flags&_FS_CASEFOLD_FL != 0 {
		return false, true
	}

	var st unix.Statfs_t

	err = unix.Fstatfs(fd, &st)
	if err != nil {
		return false, false
	}

	// Older kernels do not report case sensitivity on all filesystems.
	// Only interpret a clear flag on filesystems known to support it.
	switch uint32(st.Type) { //nolint:gosec // filesystem magic can be signed on 32-bit systems
	case unix.EXT4_SUPER_MAGIC, unix.F2FS_SUPER_MAGIC:
		return true, true
	}

	return false, false
}
