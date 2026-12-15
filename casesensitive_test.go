// SPDX-FileCopyrightText: Copyright © 2026 Ross Smith II <ross@smithii.com>
// SPDX-License-Identifier: MIT

package compat_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/rasa/compat"
)

func TestIsCaseSensitive(t *testing.T) {
	dir := tempDir(t)

	// Determine the expected result independently of IsCaseSensitive.
	name := filepath.Join(dir, "compat-case-test")
	fp, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Remove(name) })

	err = fp.Close()
	if err != nil {
		t.Fatal(err)
	}

	other := filepath.Join(dir, "COMPAT-CASE-TEST")
	fp, err = os.OpenFile(other, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)

	var want bool
	switch {
	case err == nil:
		want = true
		t.Cleanup(func() { _ = os.Remove(other) })

		err = fp.Close()
		if err != nil {
			t.Fatal(err)
		}
	case errors.Is(err, os.ErrExist):
		want = false
	default:
		t.Fatal(err)
	}

	for _, test := range []struct {
		name string
		fn   func(string) (bool, error)
	}{
		{"IsCaseSensitive", compat.IsCaseSensitive},
		{"probeCaseSensitive", compat.ProbeCaseSensitive},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := test.fn(dir)
			if err != nil {
				t.Fatal(err)
			}

			if got != want {
				t.Fatalf("%s(%q): got %v, want %v", test.name, dir, got, want)
			}
		})
	}

	// APFSX is explicitly formatted case-sensitive by the test harness.
	if testEnv.fsType == "APFSX" && !want {
		t.Fatal("APFSX: case-sensitive filesystem expected")
	}
}

func TestIsCaseSensitiveErrors(t *testing.T) {
	dir := tempDir(t)

	name := filepath.Join(dir, "does-not-exist")

	_, err := compat.IsCaseSensitive(name)
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("IsCaseSensitive(%q): got %v, want os.ErrNotExist", name, err)
	}

	_, err = compat.ProbeCaseSensitive(name)
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("probeCaseSensitive(%q): got %v, want os.ErrNotExist", name, err)
	}

	fp, err := os.CreateTemp(dir, "case-*")
	if err != nil {
		t.Fatal(err)
	}
	name = fp.Name()
	t.Cleanup(func() { _ = os.Remove(name) })

	err = fp.Close()
	if err != nil {
		t.Fatal(err)
	}

	_, err = compat.IsCaseSensitive(name)
	if !errors.Is(err, os.ErrInvalid) {
		t.Fatalf("IsCaseSensitive(%q): got %v, want os.ErrInvalid", name, err)
	}
}

func TestProbeCaseSensitiveCleanup(t *testing.T) {
	dir, err := os.MkdirTemp(tempDir(t), "case-*")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })

	_, err = compat.ProbeCaseSensitive(dir)
	if err != nil {
		t.Fatal(err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 0 {
		t.Fatalf("probeCaseSensitive(%q): got %d directory entries, want 0", dir, len(entries))
	}
}
