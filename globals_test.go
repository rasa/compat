// SPDX-FileCopyrightText: Copyright © 2025 Ross Smith II <ross@smithii.com>
// SPDX-License-Identifier: MIT

package compat_test

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/rasa/compat"
)

const optionCount = 13

func allOptions() []compat.Option {
	opts := make([]compat.Option, 0, optionCount)
	opts = append(opts, compat.WithAtomicity(true))
	opts = append(opts, compat.WithBTime(time.Unix(0, 0).UTC()))
	opts = append(opts, compat.WithCTime(time.Unix(1, 0).UTC()))
	opts = append(opts, compat.WithDefaultFileMode(perm777))
	opts = append(opts, compat.WithDeleteOnClose(true))
	opts = append(opts, compat.WithFileMode(perm777))
	opts = append(opts, compat.WithOpenFlags(os.O_CREATE))
	opts = append(opts, compat.WithKeepFileMode(true))
	opts = append(opts, compat.WithNonAtomicReplace(true))
	opts = append(opts, compat.WithReadOnlyMode(compat.ReadOnlyModeFromPermissions))
	opts = append(opts, compat.WithRetryTimeout(1*time.Second))
	opts = append(opts, compat.WithSetSymlinkOwner(true))
	opts = append(opts, compat.WithSkipACLs(true))

	return opts
}

func TestGetOptions(t *testing.T) {
	opts := allOptions()

	compat.SetOptions(opts...)
	defer compat.SetOptions(compat.WithBTime(time.Time{}), compat.WithCTime(time.Time{}))

	o := compat.GetOptions()
	got := len(o)

	want := reflect.TypeFor[compat.Options]().NumField()
	if got != want {
		t.Fatalf("got %d, want %d", got, want)
	}
}

func TestBuildOptions(t *testing.T) {
	compat.SetOptions(allOptions()...)
	defer compat.SetOptions(compat.WithBTime(time.Time{}), compat.WithCTime(time.Time{}))

	fopts := compat.BuildOptions()
	got := fopts.String()
	want := `atomically:       true
btime:            1970-01-01 00:00:00 +0000 UTC
ctime:            1970-01-01 00:00:01 +0000 UTC
defaultFileMode:  0o777 (-rwxrwxrwx)
deleteOnClose:    true
fileMode:         0o777 (-rwxrwxrwx)
openFlags:        $flags
keepFileMode:     true
nonAtomicReplace: true
readOnlyMode:     1
retryTimeout:     1s
setSymlinkOwner:  true
skipACLs:         true
`
	flags := fmt.Sprintf("0x%x", os.O_CREATE)

	want = strings.ReplaceAll(want, "$flags", flags)
	if got != want {
		t.Fatalf("got:\n---\n%v\n---\nwant:\n---\n%v\n---\n", got, want)
	}
}

func TestBuildOptions2(t *testing.T) {
	opts := allOptions()

	compat.SetOptions(opts...)
	defer compat.SetOptions(compat.WithBTime(time.Time{}), compat.WithCTime(time.Time{}))

	fopts := compat.BuildOptions(opts...)
	got := fopts.String()
	want := `atomically:       true
btime:            1970-01-01 00:00:00 +0000 UTC
ctime:            1970-01-01 00:00:01 +0000 UTC
defaultFileMode:  0o777 (-rwxrwxrwx)
deleteOnClose:    true
fileMode:         0o777 (-rwxrwxrwx)
openFlags:        $flags
keepFileMode:     true
nonAtomicReplace: true
readOnlyMode:     1
retryTimeout:     1s
setSymlinkOwner:  true
skipACLs:         true
`
	flags := fmt.Sprintf("0x%x", os.O_CREATE)

	want = strings.ReplaceAll(want, "$flags", flags)
	if got != want {
		t.Fatalf("got:\n---\n%v\n---\nwant:\n---\n%v\n---\n", got, want)
	}
}
