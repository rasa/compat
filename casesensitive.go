// SPDX-FileCopyrightText: Copyright © 2026 Ross Smith II <ross@smithii.com>
// SPDX-License-Identifier: MIT

package compat

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// IsCaseSensitive reports whether file name lookup in the named directory
// is case-sensitive. If the directory is a symbolic link, the link is followed.
//
// If the OS cannot determine case sensitivity, a temporary file is created
// in the directory, looked up using a different case, and removed.
// In this case, the caller must have permission to create and remove files.
//
// Case sensitivity can vary by directory, even on the same filesystem.
func IsCaseSensitive(name string) (bool, error) {
	fi, err := os.Stat(name)
	if err != nil {
		return false, err
	}

	if !fi.IsDir() {
		return false, &os.PathError{Op: "iscasesensitive", Path: name, Err: os.ErrInvalid}
	}

	if sensitive, ok := isCaseSensitive(name); ok {
		return sensitive, nil
	}

	return probeCaseSensitive(name)
}

func probeCaseSensitive(dir string) (sensitive bool, err error) {
	fp, err := os.CreateTemp(dir, "compat-case-*")
	if err != nil {
		return false, err
	}

	name := fp.Name()

	defer func() {
		if e := os.Remove(name); e != nil {
			sensitive = false
			err = errors.Join(err, e)
		}
	}()

	err = fp.Close()
	if err != nil {
		return false, err
	}

	fi, err := os.Lstat(name)
	if err != nil {
		return false, err
	}

	// Only change the case of the file name, not the directory name.
	other := filepath.Join(dir, strings.ToUpper(filepath.Base(name)))

	fi2, err := os.Lstat(other)
	if errors.Is(err, os.ErrNotExist) {
		return true, nil
	}
	if err != nil {
		return false, err
	}

	// A different file with the same name, ignoring case, may already exist.
	return !os.SameFile(fi, fi2), nil
}
