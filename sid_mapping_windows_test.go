// SPDX-FileCopyrightText: Copyright © 2025 Ross Smith II <ross@smithii.com>
// SPDX-License-Identifier: MIT

package compat

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

func testSID(t *testing.T, value string) *windows.SID {
	t.Helper()

	sid, err := windows.StringToSid(value)
	if err != nil {
		t.Fatal(err)
	}

	return sid
}

func fixedSID(t *testing.T, value string) func() (*windows.SID, error) {
	t.Helper()
	sid := testSID(t, value)

	return func() (*windows.SID, error) { return sid, nil }
}

func TestDefaultWindowsOwnershipIDs(t *testing.T) {
	local, primary := getAccountDomainSID, getPrimaryDomainSID

	t.Cleanup(func() { getAccountDomainSID, getPrimaryDomainSID = local, primary })
	getAccountDomainSID = fixedSID(t, "S-1-5-21-10-11-12")
	getPrimaryDomainSID = fixedSID(t, "S-1-5-21-20-21-22")
	session := fixedSID(t, "S-1-5-5-22-33")
	offset := func(account *windows.SID) (uint32, error) {
		switch account.SubAuthority(1) {
		case 30:
			return 0x200000, nil
		case 40:
			return 0x300000, nil
		case 50:
			return 0, errors.New("trust unavailable")
		}

		return accountOffset(account)
	}

	tests := []struct {
		sid  string
		want int
	}{
		{"S-1-0-0", UnknownID},
		{"S-1-1-0", UnknownID},
		{"S-1-5-4", 4},
		{"S-1-5-6", 6},
		{"S-1-5-7", 7},
		{"S-1-5-11", 11},
		{"S-1-5-18", 18},
		{"S-1-5-19", 19},
		{"S-1-5-20", 20},
		{"S-1-5-32-544", 544},
		{"S-1-5-32-545", 545},
		{"S-1-5-64-10", 0x4000a},
		{"S-1-2-0", 0x10200},
		{"S-1-3-0", 0x10300},
		{"S-1-3-1", 0x10301},
		{"S-1-16-8192", 0x62000},
		{"S-1-5-5-22-33", 0xfff},
		{"S-1-5-5-22-34", 0xffe},
		{"S-1-5-21-10-11-12-1001", 0x30000 + 1001},
		{"S-1-5-21-20-21-22-1001", 0x100000 + 1001},
		{"S-1-5-21-30-31-32-1001", 0x200000 + 1001},
		{"S-1-5-21-40-41-42-1001", 0x300000 + 1001},
		{"S-1-5-21-50-51-52-1001", UnknownID},
		{"S-1-5-5-22", UnknownID},
		{"S-1-5-32-544-1", UnknownID},
		{"S-1-5-21-10-11-12", UnknownID},
		{"S-1-5-999-1", UnknownID},
		{"S-1-5-21-10-11-12-4294967294", UnknownID},
	}
	for _, tt := range tests {
		t.Run(tt.sid, func(t *testing.T) {
			got, err := defaultSIDToPOSIXID(testSID(t, tt.sid), offset, session)
			if got != tt.want || (err != nil) != (tt.want == UnknownID) {
				t.Fatalf("got (%d, %v), want %d", got, err, tt.want)
			}
		})
	}
}

func TestWindowsSIDToPOSIXUIDAndGID(t *testing.T) {
	local, primary, session := getAccountDomainSID, getPrimaryDomainSID, getLogonSID
	configured := configuredSIDMappings

	t.Cleanup(func() {
		getAccountDomainSID, getPrimaryDomainSID, getLogonSID = local, primary, session
		configuredSIDMappings = configured
	})
	getAccountDomainSID = fixedSID(t, "S-1-5-21-111-222-333")
	getPrimaryDomainSID = fixedSID(t, "S-1-5-21-999-888-777")
	getLogonSID = fixedSID(t, "S-1-5-5-0-1")

	mappings, err := readSIDMappings(strings.NewReader("1000::S-1-5-19\n:2000:S-1-5-20\n:0:S-1-1-0\n"))
	if err != nil {
		t.Fatal(err)
	}

	configuredSIDMappings = func() (map[sidMappingKey]uint32, error) { return mappings, nil }

	tests := []struct {
		name, sid string
		uid, gid  int
	}{
		{"current logon", "S-1-5-5-0-1", 4095, 4095},
		{"other logon", "S-1-5-5-1-1", 4094, 4094},
		{"administrators", "S-1-5-32-544", 544, 544},
		{"backup operators", "S-1-5-32-551", 551, 551},
		{"local administrator", "S-1-5-21-111-222-333-500", 197108, 197108},
		{"primary domain administrator", "S-1-5-21-999-888-777-500", 1049076, 1049076},
		{"domain users", "S-1-5-21-999-888-777-513", 1049089, 1049089},
		{"high integrity", "S-1-16-12288", 405504, 405504},
		{"local service UID override", "S-1-5-19", 1000, 19},
		{"network service GID override", "S-1-5-20", 20, 2000},
		{"everyone GID override", "S-1-1-0", UnknownID, 0},
		{"null SID", "S-1-0-0", UnknownID, UnknownID},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sid := testSID(t, tt.sid)

			uid, err := sidToPOSIXID(sid, false)
			if uid != tt.uid || (err != nil) != (tt.uid == UnknownID) {
				t.Errorf("UID(%s) = (%d, %v), want %d", tt.sid, uid, err, tt.uid)
			}

			gid, err := sidToPOSIXID(sid, true)
			if gid != tt.gid || (err != nil) != (tt.gid == UnknownID) {
				t.Errorf("GID(%s) = (%d, %v), want %d", tt.sid, gid, err, tt.gid)
			}
		})
	}
}

func TestWindowsPOSIXIDRange(t *testing.T) {
	got, err := posixID(0x80000000, 1001)
	if strconv.IntSize == 64 {
		if err != nil || uint32(got) != 0x800003e9 {
			t.Fatalf("high trust offset: %d, %v", got, err)
		}
	} else if err == nil || got != UnknownID {
		t.Fatalf("unrepresentable ID: %d, %v", got, err)
	}

	for _, rid := range []uint32{1, 2} {
		if got, err := posixID(math.MaxUint32-1, rid); err == nil || got != UnknownID {
			t.Fatalf("overflow or reserved ID: %d, %v", got, err)
		}
	}
}

func TestExplicitWindowsOwnershipIDs(t *testing.T) {
	const system = "S-1-5-18"

	mappings, err := readSIDMappings(strings.NewReader("# explicit mappings\n0::" + system + "\n:123:" + system + "\n"))
	if err != nil {
		t.Fatal(err)
	}

	saved := configuredSIDMappings
	configuredSIDMappings = func() (map[sidMappingKey]uint32, error) { return mappings, nil }

	t.Cleanup(func() { configuredSIDMappings = saved })

	sid := testSID(t, system)
	for group, want := range map[bool]int{false: 0, true: 123} {
		if got, err := sidToPOSIXID(sid, group); got != want || err != nil {
			t.Fatalf("group=%v: %d, %v", group, got, err)
		}
	}

	if got, err := sidToPOSIXID(testSID(t, "S-1-5-19"), false); got != 19 || err != nil {
		t.Fatalf("unlisted SID: %d, %v", got, err)
	}

	for _, bad := range []string{"::" + system, "abc::" + system, "1::invalid", "4294967295::" + system, "1::" + system + "\n2::" + system} {
		if _, err := readSIDMappings(strings.NewReader(bad)); err == nil {
			t.Errorf("accepted invalid record %q", bad)
		}
	}
}

func TestWindowsUnresolvedOwnerKeepsNumericIDs(t *testing.T) {
	const missing = "S-1-5-21-314159265-271828182-161803398-4290001"

	saved := configuredSIDMappings
	mappings := map[sidMappingKey]uint32{{missing, false}: 1001}
	configuredSIDMappings = func() (map[sidMappingKey]uint32, error) { return mappings, nil }

	t.Cleanup(func() { configuredSIDMappings = saved })

	uid, gid, user, _, err := ownershipFromSIDs(testSID(t, missing), testSID(t, "S-1-5-32-545"))
	if err == nil || uid != 1001 || gid != 545 || user != "" {
		t.Fatalf("unresolved owner: uid=%d gid=%d user=%q err=%v", uid, gid, user, err)
	}
}
