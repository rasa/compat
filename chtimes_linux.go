// SPDX-FileCopyrightText: Copyright © 2026 Ross Smith II <ross@smithii.com>
// SPDX-License-Identifier: MIT

//go:build linux && !tinygo

package compat

import (
	"encoding/binary"
	"errors"
	"math"
	"strconv"
	"time"

	"golang.org/x/sys/unix"
)

const (
	supportsBTimeSetting = true
	supportsCTimeSetting = false
)

func setFileTimes(name string, times FileTimes) error {
	// Pin the target across filesystem detection and both updates. In particular,
	// user.cifs.creationtime would be ordinary user data on a local filesystem.
	fd, err := unix.Open(name, unix.O_PATH|unix.O_CLOEXEC, 0)
	if err != nil {
		return err
	}
	defer unix.Close(fd)

	var fs unix.Statfs_t

	err = unix.Fstatfs(fd, &fs)
	if err != nil {
		return err
	}

	attr, value, err := birthAttribute(statfsMagic(fs), times.BTime)
	if err != nil {
		return err
	}

	path := "/proc/self/fd/" + strconv.Itoa(fd)

	size, err := unix.Getxattr(path, attr, nil)
	if errors.Is(err, unix.ENODATA) || errors.Is(err, unix.EOPNOTSUPP) {
		return errors.ErrUnsupported
	}

	if err != nil {
		return err
	}

	if size != len(value) {
		return errors.ErrUnsupported
	}

	ts, err := accessModTimes(times.ATime, times.MTime)
	if err != nil {
		return err
	}

	err = unix.Setxattr(path, attr, value, unix.XATTR_REPLACE)
	if err != nil {
		if errors.Is(err, unix.EOPNOTSUPP) || errors.Is(err, unix.ENODATA) {
			return errors.ErrUnsupported
		}

		return err
	}

	if times.ATime.IsZero() && times.MTime.IsZero() {
		return nil
	}

	return unix.UtimesNanoAt(unix.AT_FDCWD, path, ts[:], 0)
}

func statfsMagic(fs unix.Statfs_t) int64 {
	return int64(fs.Type) //nolint:unconvert // Type is 32 bits on some architectures.
}

func birthAttribute(magic int64, btime time.Time) (string, []byte, error) {
	var attr string

	// Statfs.Type can be a signed 32-bit field. Compare the low 32 bits.
	switch magic & math.MaxUint32 {
	case unix.CIFS_SUPER_MAGIC, unix.SMB2_SUPER_MAGIC:
		attr = "user.cifs.creationtime"
	case unix.FUSE_SUPER_MAGIC:
		// NTFS-3G exposes the real creation time in the system namespace.
		attr = "system.ntfs_crtime"
	default:
		return "", nil, errors.ErrUnsupported
	}

	ticks := fileTimeTicks(btime)

	const maxSeconds = math.MaxInt64/ntTicksPerSecond - ntEpochOffsetSeconds

	if btime.Unix() < -ntEpochOffsetSeconds || ticks <= 0 || btime.Unix() > maxSeconds {
		return "", nil, unix.ERANGE
	}

	value := binary.NativeEndian.AppendUint64(nil, uint64(ticks))

	return attr, value, nil
}
