// SPDX-FileCopyrightText: Copyright © 2026 Ross Smith II <ross@smithii.com>
// SPDX-License-Identifier: MIT

package compat

import (
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/rasa/compat/golang"
)

const (
	supportsBTimeSetting = true
	supportsCTimeSetting = true
)

func setFileTimes(name string, times FileTimes) error {
	path, err := windows.UTF16PtrFromString(golang.FixLongPath(name))
	if err != nil {
		return err
	}
	h, err := windows.CreateFile(path, windows.FILE_WRITE_ATTRIBUTES,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h) //nolint:errcheck

	bi := golang.FILE_BASIC_INFO{
		CreationTime:   fileTimeTicks(times.BTime),
		LastAccessTime: fileTimeTicks(times.ATime),
		LastWriteTime:  fileTimeTicks(times.MTime),
		ChangedTime:    fileTimeTicks(times.CTime),
	}
	return windows.SetFileInformationByHandle(h, windows.FileBasicInfo, (*byte)(unsafe.Pointer(&bi)), uint32(unsafe.Sizeof(bi)))
}
