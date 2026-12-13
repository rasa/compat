// SPDX-FileCopyrightText: Copyright (c) 2025 Ross Smith II <ross@smithii.com>
// SPDX-License-Identifier: MIT

//go:build darwin && !tinygo

package compat_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const (
	defaultMountBase  = "/Volumes"
	defaultMountPoint = defaultMountBase + "/"
)

var fsTests = []fsTest{
	{nativeFS, testVars{}},
	{"APFS", testVars{}},
	{"APFSX", testVars{}},
	{"HFS+", testVars{}},
	{"HFS+J", testVars{}},
	{"HFSX", testVars{}},
	{"JHFS+", testVars{}},
	{"JHFS+X", testVars{}},
	{"UDF", testVars{
		atimeGranularity: 86400,
	}},
	// 2 second difference, plus 1 second
	{"ExFAT", testVars{
		noACLs:                  true,
		noSymlinks:              true,
		noHardLinks:             true,
		atimeGranularity:        2,
		btimeGranularity:        2,
		ctimeGranularity:        2,
		mtimeGranularity:        2,
		btimeSymlinkGranularity: -1,
	}},
	{"FAT32", testVars{
		noACLs:                  true,
		noSymlinks:              true,
		noHardLinks:             true,
		atimeGranularity:        86400,
		btimeGranularity:        2,
		ctimeGranularity:        2,
		mtimeGranularity:        2,
		btimeSymlinkGranularity: -1,
	}},
}

func testMain(m *testing.M, fsToTest, nativeFSType, fsPath string) int { //nolint:funlen,gocognit
	if tempPath != "" && !strings.HasSuffix(tempPath, "/") {
		tempPath += "/"
	}

	code := -1
	supported := []string{allFS}

	workdir, err := os.MkdirTemp("", "compat-fs-*")
	if err != nil {
		fmt.Printf("cannot create temp workdir: %v\n", err)

		return 1
	}
	defer removeIt(workdir)

	testsToRun := 0

	for _, fsTest := range fsTests {
		supported = append(supported, fsTest.fsName)
		fsNameUpper := strings.ToUpper(fsTest.fsName)

		fsToTestUpper := strings.ToUpper(fsToTest)
		if fsToTest != "" && fsToTestUpper != strings.ToUpper(allFS) && fsToTestUpper != fsNameUpper {
			continue
		}

		testsToRun++
	}

	n := 0

	for _, fsTest := range fsTests {
		fsNameUpper := strings.ToUpper(fsTest.fsName)

		fsToTestUpper := strings.ToUpper(fsToTest)
		if fsToTest != "" && fsToTestUpper != strings.ToUpper(allFS) && fsToTestUpper != fsNameUpper {
			continue
		}

		n++

		fsName := fsTest.fsName
		if fsTest.fsName == nativeFS {
			fsTest.vars.fsType = testEnv.fsType
			fsName += " (" + nativeFSType + ")"
		}

		testEnv = fsTest.vars

		if fsTest.fsName != nativeFS {
			testEnv.fsType = fsTest.fsName
			tempPath = getMountPoint()
		}

		if fsPath != "" {
			tempPath = fsPath
		}

		mountPath := tempPath
		if mountPath == "" {
			mountPath = os.TempDir()
		}

		fmt.Printf(
			"%d/%d: Testing on %v filesystem mounted on %v on %v/%v\n",
			n,
			testsToRun,
			fsName,
			mountPath,
			runtime.GOOS,
			runtime.GOARCH,
		)

		if fsTest.fsName == nativeFS {
			code = m.Run()
			if code != 0 {
				return code
			}

			continue
		}

		spec, ok := mkfsSpecFor(fsTest.fsName)
		if !ok {
			fmt.Printf("Skipping testing on %v: unsupported on macOS\n", fsTest.fsName)

			code = 0

			continue
		}

		missing := 0

		for _, bin := range []string{"hdiutil"} {
			if _, err := exec.LookPath(bin); err != nil {
				fmt.Printf("Skipping testing on %v: missing tool %q\n", fsTest.fsName, bin)

				missing++
			}
		}

		if missing > 0 {
			code = 0

			continue
		}

		imgPath := filepath.Join(workdir, "img-"+strings.ToLower(fsTest.fsName)+".sparseimage")

		_, err := runCapture("hdiutil", "create",
			"-size", normalizeSize(tempSize),
			"-type", "SPARSE",
			"-fs", spec.fsArg,
			"-volname", spec.volname,
			"-ov",
			imgPath)
		if err != nil {
			fmt.Printf("Skipping testing on %v: hdiutil create: %v\n", fsTest.fsName, err)

			code = 0

			continue
		}

		mntBase := defaultMountBase

		_, err = os.Stat(mntBase)
		if err != nil {
			mntBase = workdir
		}

		mnt, err := os.MkdirTemp(mntBase, "mnt-*")
		if err != nil {
			_ = os.Remove(imgPath)

			fmt.Printf("Skipping testing on %v: mkdir: %v\n", fsTest.fsName, err)

			code = 0

			continue
		}

		out, err := runCapture("hdiutil", "attach", "-nobrowse", "-owners", "on", "-mountpoint", mnt, imgPath)
		if err != nil {
			_ = os.RemoveAll(mnt)
			_ = os.Remove(imgPath)

			fmt.Printf("Skipping testing on %v: hdiutil attach: %v\n", fsTest.fsName, err)

			code = 0

			continue
		}

		dev := parseDiskFromAttach(out)
		if dev == "" {
			_ = os.RemoveAll(mnt)
			_ = os.Remove(imgPath)

			fmt.Printf("Skipping testing on %v: could not parse disk node from attach output\n", fsTest.fsName)

			code = 0

			continue
		}

		fsTest.vars.fsType = fsTest.fsName
		tempPath = mnt
		testEnv = fsTest.vars

		code = m.Run()

		_, _ = runCapture("hdiutil", "detach", dev)
		_ = os.RemoveAll(mnt)
		_ = os.Remove(imgPath)

		if code != 0 {
			return code
		}
	}

	if code == 0 {
		return 0
	}

	fmt.Printf("Unsupported filesystem: %q; use one of %v\n", fsToTest, strings.Join(supported, ","))

	return 1
}

func getMountPoint() string {
	base := defaultMountBase
	if _, err := os.Stat(base); err != nil {
		base = os.TempDir()
	}

	return filepath.Join(base, "compat-fs-"+randomBase36String(8)) + "/"
}

type mkSpec struct {
	fsArg   string // value to pass to: hdiutil create -fs <fsArg>
	volname string // value for -volname
}

func mkfsSpecFor(fsName string) (mkSpec, bool) {
	name := strings.ToUpper(fsName)
	switch name {
	case "APFS", "HFS+", "HFS+J", "HFSX", "JHFS+", "JHFS+X", "UDF":
		return mkSpec{fsArg: name, volname: "compatfs"}, true
	case "APFSX":
		return mkSpec{fsArg: "Case-sensitive APFS", volname: "compatfs"}, true
	case "EXFAT":
		return mkSpec{fsArg: "ExFAT", volname: "compatfs"}, true
	case "FAT32":
		return mkSpec{fsArg: "MS-DOS FAT32", volname: "COMPATFS"}, true
	case "FAT":
		return mkSpec{fsArg: "MS-DOS FAT16", volname: "COMPATFS"}, true
	default:
		return mkSpec{}, false
	}
}

// Extract /dev/diskN from hdiutil attach output (works with/without -mountpoint).
func parseDiskFromAttach(out string) string {
	for line := range strings.SplitSeq(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 && strings.HasPrefix(fields[0], "/dev/disk") {
			// Return base node (/dev/diskN), trim any slice suffix like /dev/diskNs1
			dev := fields[0]
			if i := strings.Index(dev, "s"); i > 0 {
				return dev[:i]
			}

			return dev
		}
	}

	return ""
}
