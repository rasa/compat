// SPDX-FileCopyrightText: Copyright (c) 2025 Ross Smith II <ross@smithii.com>
// SPDX-License-Identifier: MIT

package compat_test

import (
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/rasa/compat"
)

var invalidSIDs = [][]byte{
	// S-0-0-0
	{
		0, 1, // Revision=0 (invalid), SubAuthorityCount=1
		0, 0, 0, 0, 0, 0, // IdentifierAuthority=0
		0, 0, 0, 0, // SubAuthority[0]=0
	},
	// S-2-0-0
	{
		2, 1, // Revision=2 (invalid), SubAuthorityCount=1
		0, 0, 0, 0, 0, 0, // IdentifierAuthority=0
		0, 0, 0, 0, // SubAuthority[0]=0
	},
	// Revision = 0 (should be 1)
	{
		0,                // Revision (invalid)
		1,                // SubAuthorityCount
		0, 0, 0, 0, 0, 5, // IdentifierAuthority = SECURITY_NT_AUTHORITY
		32, 0, 0, 0, // SubAuthority[0] = 32
	},
	// Too many subauthorities (declares 16, max is 15)
	func() []byte {
		raw := []byte{
			1, 16, // Revision = 1, SubAuthorityCount = 16 (invalid)
			0, 0, 0, 0, 0, 5, // IdentifierAuthority = 5
		}
		// Add 16 subauthorities (should be max 15)
		for i := range 16 {
			raw = append(raw, byte(i), 0, 0, 0)
		}

		return raw
	}(),
}

/*
// CopySid copies invalid SIDs.
func TestStatPosixWindowsCopySidInvalid(t *testing.T) {
	for i, raw := range invalidSIDs {
		sid := (*windows.SID)(unsafe.Pointer(&raw[0]))
		_, err := compat.CopySid(sid)
		if err == nil {
			t.Fatalf("test %d: %q: got nil, want an error", i+1, sid.String())
		}
	}
}
*/

func TestStatPosixWindowsCopySidInvalidNil(t *testing.T) {
	_, err := compat.CopySid(nil)
	if err == nil {
		t.Fatal("got nil, want an error")
	}
}

func TestStatPosixWindowsEqualDomainSidInvalid(t *testing.T) {
	for i, raw := range invalidSIDs {
		sid := (*windows.SID)(unsafe.Pointer(&raw[0]))

		_, err := compat.EqualDomainSid(sid, sid)
		if err == nil {
			t.Fatalf("test %d: %q: got nil, want an error", i+1, sid.String())
		}
	}
}

func TestStatPosixWindowsEqualDomainSidInvalidNil(t *testing.T) {
	_, err := compat.EqualDomainSid(nil, nil)
	if err == nil {
		t.Fatal("got nil, want an error")
	}
}

func TestStatPosixWindowsGetFileOwnerAndGroupSIDs(t *testing.T) {
	name, err := createTempFile(t)
	if err != nil {
		t.Fatal(err)
	}

	ownerSID, groupSID, err := compat.GetFileOwnerAndGroupSIDs(name)
	if err != nil {
		t.Fatalf("got %q, want nil", err)
	}

	if !compat.IsValidSid(ownerSID) {
		t.Fatalf("got an invalid owner SID: %v", ownerSID.String())
	}

	if !compat.IsValidSid(groupSID) {
		t.Fatalf("got an invalid group SID: %v", groupSID.String())
	}
}

func TestStatPosixWindowsGetFileOwnerAndGroupSIDsInvalid(t *testing.T) {
	_, _, err := compat.GetFileOwnerAndGroupSIDs(invalidName)
	if err == nil {
		t.Fatal("got nil, want an error")
	}
}

func TestStatPosixWindowsGetAccountDomainSID(t *testing.T) {
	sid, err := compat.GetAccountDomainSID()
	if err != nil {
		t.Fatalf("got %q, want nil", err)
	}

	if !compat.IsValidSid(sid) {
		t.Fatalf("got an invalid SID: %v", sid.String())
	}
}

func TestStatPosixWindowsGetRid(t *testing.T) {
	// Build a SID manually: S-1-5-32-544 (Administrators)
	raw := []byte{
		1,                // Revision
		2,                // SubAuthorityCount (2 subauthorities)
		0, 0, 0, 0, 0, 5, // IdentifierAuthority = 5 (SECURITY_NT_AUTHORITY)
		32, 0, 0, 0, // SubAuthority[0] = 32 (BUILTIN domain)
		0x20, 0x02, 0, 0, // SubAuthority[1] = 544 (Administrators)
	}

	sid := (*windows.SID)(unsafe.Pointer(&raw[0]))

	rid, err := compat.GetRID(sid)
	if err != nil {
		t.Fatalf("got %q, want nil", err)
	}

	if rid != 544 {
		t.Fatalf("got %d, want RID 544", rid)
	}
}

func TestStatPosixWindowsGetRidInvalid(t *testing.T) {
	raw := []byte{
		1,                // Revision
		0,                // SubAuthorityCount (this is what we want to test)
		0, 0, 0, 0, 0, 0, // IdentifierAuthority (6 bytes)
		// no SubAuthorities follow because count = 0
	}

	sid := (*windows.SID)(unsafe.Pointer(&raw[0]))

	_, err := compat.GetRID(sid)
	if err == nil {
		t.Fatal("got nil, want an error")
	}
}

func TestStatPosixWindowsGetRidInvalidNil(t *testing.T) {
	_, err := compat.GetRID(nil)
	if err == nil {
		t.Fatal("got nil, want an error")
	}
}

func TestStatPosixWindowsGetUserGroup(t *testing.T) {
	name, err := createTempFile(t)
	if err != nil {
		t.Fatal(err)
	}

	_, _, _, _, err = compat.GetUserGroup(name)
	if err != nil {
		t.Fatalf("got %q, want nil", err)
	}
}

func TestStatPosixWindowsGetUserGroupInvalid(t *testing.T) {
	_, _, _, _, err := compat.GetUserGroup(invalidName)
	if err == nil {
		t.Fatal("got nil, want an error")
	}
}

func TestStatPosixWindowsIsValidSidInvalid(t *testing.T) {
	for i, raw := range invalidSIDs {
		sid := (*windows.SID)(unsafe.Pointer(&raw[0]))

		b := compat.IsValidSid(sid)
		if b {
			t.Fatalf("test %d: %q: got true, want false", i+1, sid.String())
		}
	}
}

func TestStatPosixWindowsIsValidSidInvalidNil(t *testing.T) {
	b := compat.IsValidSid(nil)
	if b {
		t.Fatal("got true, want false")
	}
}

func TestStatPosixWindowsLSAOpenPolicy(t *testing.T) {
	_, err := compat.LSAOpenPolicy(nil, compat.POLICY_VIEW_LOCAL_INFORMATION)
	if err != nil {
		t.Fatalf("got %q, want nil", err)
	}
}

func TestStatPosixWindowsLSAOpenPolicyInvalid(t *testing.T) {
	access := ^uint32(0) // all bits set

	_, err := compat.LSAOpenPolicy(nil, access)
	if err == nil {
		t.Fatal("got nil, want an error")
	}
}

func TestStatPosixWindowsNameFromSID(t *testing.T) {
	sid, err := windows.StringToSid("S-1-5-18") // NT AUTHORITY\\SYSTEM
	if err != nil {
		t.Fatalf("failed to create SID: %v", err)
	}

	_, err = compat.NameFromSID(sid)
	if err != nil {
		t.Fatalf("got %q, want nil", err)
	}
}

func TestStatPosixWindowsNameFromSIDInvalid(t *testing.T) {
	for i, raw := range invalidSIDs {
		sid := (*windows.SID)(unsafe.Pointer(&raw[0]))

		_, err := compat.NameFromSID(sid)
		if err == nil {
			t.Fatalf("test %d: %q: got nil, want an error", i+1, sid.String())
		}
	}
}

func TestStatPosixWindowsNameFromSIDInvalidNil(t *testing.T) {
	_, err := compat.NameFromSID(nil)
	if err == nil {
		t.Fatal("got nil, want an error")
	}
}

func TestStatPosixWindowsSIDToPOSIXIDInvalid(t *testing.T) {
	for i, raw := range invalidSIDs {
		sid := (*windows.SID)(unsafe.Pointer(&raw[0]))

		_, err := compat.SIDToPOSIXID(sid, false)
		if err == nil {
			t.Fatalf("test %d: %q: got nil, want an error", i+1, sid.String())
		}
	}
}

func TestStatPosixWindowsSIDToPOSIXIDInvalidNil(t *testing.T) {
	_, err := compat.SIDToPOSIXID(nil, false)
	if err == nil {
		t.Fatal("got nil, want an error")
	}
}
