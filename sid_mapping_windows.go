// SPDX-FileCopyrightText: Copyright © 2025 Ross Smith II <ross@smithii.com>
// SPDX-License-Identifier: MIT

package compat

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/sys/windows"
)

type sidMappingKey struct {
	sid   string
	group bool
}

// Read the explicit UID:GID:SID records once, so all ownership APIs agree.
var configuredSIDMappings = sync.OnceValues(func() (map[sidMappingKey]uint32, error) {
	path := os.Getenv("COMPAT_USER_MAPPING")
	if path == "" {
		return nil, nil
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	mappings, err := readSIDMappings(file)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	return mappings, nil
})

func readSIDMappings(reader io.Reader) (map[sidMappingKey]uint32, error) {
	mappings := make(map[sidMappingKey]uint32)

	scanner := bufio.NewScanner(reader)
	for line := 1; scanner.Scan(); line++ {
		record := strings.TrimSpace(scanner.Text())
		if record == "" || strings.HasPrefix(record, "#") {
			continue
		}

		fields := strings.Split(record, ":")
		if len(fields) != 3 || (fields[0] == "" && fields[1] == "") {
			return nil, fmt.Errorf("line %d: expected UID:GID:SID with an explicit ID", line)
		}

		sid, err := windows.StringToSid(fields[2])
		if err != nil || !strings.HasPrefix(fields[2], "S-") || !isValidSid(sid) {
			return nil, fmt.Errorf("line %d: invalid SID %q", line, fields[2])
		}

		for i, field := range fields[:2] {
			if field == "" {
				continue
			}

			value, err := strconv.ParseUint(field, 10, 32)
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", line, err)
			}

			id := uint32(value)
			if _, err := posixID(0, id); err != nil {
				return nil, fmt.Errorf("line %d: %w", line, err)
			}

			key := sidMappingKey{sid.String(), i == 1}
			if prev, ok := mappings[key]; ok && prev != id {
				return nil, fmt.Errorf("line %d: conflicting IDs for %s", line, key.sid)
			}

			mappings[key] = id
		}
	}

	return mappings, scanner.Err()
}
