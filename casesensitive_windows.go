// SPDX-FileCopyrightText: Copyright © 2026 Ross Smith II <ross@smithii.com>
// SPDX-License-Identifier: MIT

//go:build windows && !tinygo

package compat

import (
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

func isCaseSensitive(name string) (bool, bool) {
	fp, err := os.Open(name)
	if err != nil {
		return false, false
	}
	defer fp.Close() //nolint:errcheck

	var flags uint32

	// https://learn.microsoft.com/en-us/windows/win32/api/minwinbase/ne-minwinbase-file_info_by_handle_class
	err = windows.GetFileInformationByHandleEx(
		windows.Handle(fp.Fd()),
		windows.FileCaseSensitiveInfo,
		(*byte)(unsafe.Pointer(&flags)),
		uint32(unsafe.Sizeof(flags)),
	)
	if err != nil {
		return false, false
	}

	return flags&windows.FILE_CS_FLAG_CASE_SENSITIVE_DIR != 0, true
}
