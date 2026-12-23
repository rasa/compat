// SPDX-FileCopyrightText: Copyright © 2025 Ross Smith II <ross@smithii.com>
// SPDX-License-Identifier: MIT

//go:build windows

package compat

import (
	"errors"
	"fmt"
	"math"
	"os"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	PolicyAccountDomainInformation = 5
	POLICY_VIEW_LOCAL_INFORMATION  = 0x00000001
	OWNER_SECURITY_INFORMATION     = 0x00000001
	GROUP_SECURITY_INFORMATION     = 0x00000002
)

type LSA_UNICODE_STRING struct {
	Length        uint16
	MaximumLength uint16
	Buffer        *uint16
}

type LSA_OBJECT_ATTRIBUTES struct {
	Length                   uint32
	RootDirectory            uintptr
	ObjectName               *LSA_UNICODE_STRING
	Attributes               uint32
	SecurityDescriptor       uintptr
	SecurityQualityOfService uintptr
}

type LSA_POLICY_ACCOUNT_DOMAIN_INFO struct {
	DomainName LSA_UNICODE_STRING
	DomainSid  *windows.SID
}

var (
	modadvapi32                   = windows.NewLazySystemDLL("advapi32.dll")
	procEqualDomainSid            = modadvapi32.NewProc("EqualDomainSid")
	procLsaOpenPolicy             = modadvapi32.NewProc("LsaOpenPolicy")
	procLsaQueryInformationPolicy = modadvapi32.NewProc("LsaQueryInformationPolicy")
	procLsaQueryTrustedDomainInfo = modadvapi32.NewProc("LsaQueryTrustedDomainInfo")
	procLsaFreeMemory             = modadvapi32.NewProc("LsaFreeMemory")
	procLsaClose                  = modadvapi32.NewProc("LsaClose")
	procNetGetDCName              = windows.NewLazySystemDLL("netapi32.dll").NewProc("NetGetDCName")
)

func getFileOwnerAndGroupSIDs(name string) (*windows.SID, *windows.SID, error) {
	sd, err := windows.GetNamedSecurityInfo(
		name,
		windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.GROUP_SECURITY_INFORMATION,
	)
	if err != nil {
		return nil, nil, err
	}

	owner, _, err := sd.Owner()
	if err != nil {
		return nil, nil, err
	}

	group, _, err := sd.Group()

	return owner, group, err
}

const policyDnsDomainInformation = 12

type policyDNSDomainInfo struct {
	name, dnsDomain, dnsForest LSA_UNICODE_STRING
	guid                       windows.GUID
	sid                        *windows.SID
}

// The account domain is the local SAM. The DNS domain is absent on a workgroup machine.
func queryDomainSID(class uintptr) (*windows.SID, error) {
	handle, err := lsaOpenPolicy(nil, POLICY_VIEW_LOCAL_INFORMATION)
	if err != nil {
		return nil, err
	}
	defer procLsaClose.Call(uintptr(handle))

	var buffer unsafe.Pointer

	status, _, _ := procLsaQueryInformationPolicy.Call(uintptr(handle), class, uintptr(unsafe.Pointer(&buffer)))
	if status != 0 {
		return nil, windows.NTStatus(status)
	}
	defer procLsaFreeMemory.Call(uintptr(buffer))

	if class == policyDnsDomainInformation {
		sid := (*policyDNSDomainInfo)(buffer).sid
		if sid == nil {
			return nil, nil
		}

		return copySid(sid)
	}

	return copySid((*LSA_POLICY_ACCOUNT_DOMAIN_INFO)(buffer).DomainSid)
}

var (
	getAccountDomainSID = sync.OnceValues(func() (*windows.SID, error) { return queryDomainSID(PolicyAccountDomainInformation) })
	getPrimaryDomainSID = sync.OnceValues(func() (*windows.SID, error) { return queryDomainSID(policyDnsDomainInformation) })
)

func currentLogonSID() (*windows.SID, error) {
	groups, err := windows.GetCurrentProcessToken().GetTokenGroups()
	if err != nil {
		return nil, err
	}

	for _, g := range groups.AllGroups() {
		if g.Attributes&windows.SE_GROUP_LOGON_ID == windows.SE_GROUP_LOGON_ID {
			return copySid(g.Sid)
		}
	}

	return nil, nil
}

var getLogonSID = sync.OnceValues(currentLogonSID)

// Only successful lookups are cached. A controller may be temporarily unavailable.
var trustedOffsets sync.Map // map[string]uint32 keyed by domain SID

// Ask the primary domain controller for the trust's configured POSIX offset.
func trustedDomainOffset(domain *windows.SID) (uint32, error) {
	key := domain.String()
	if offset, ok := trustedOffsets.Load(key); ok {
		return offset.(uint32), nil
	}

	var dc *uint16

	status, _, _ := procNetGetDCName.Call(0, 0, uintptr(unsafe.Pointer(&dc)))
	if status != 0 {
		return 0, windows.Errno(status)
	}
	defer windows.NetApiBufferFree((*byte)(unsafe.Pointer(dc)))

	var server windows.NTUnicodeString
	windows.RtlInitUnicodeString(&server, dc)

	handle, err := lsaOpenPolicy(&server, POLICY_VIEW_LOCAL_INFORMATION)
	if err != nil {
		return 0, err
	}
	defer procLsaClose.Call(uintptr(handle))

	const trustedPosixOffsetInformation = 3

	var offset *uint32

	status, _, _ = procLsaQueryTrustedDomainInfo.Call(
		uintptr(handle),
		uintptr(unsafe.Pointer(domain)),
		trustedPosixOffsetInformation,
		uintptr(unsafe.Pointer(&offset)),
	)
	if status != 0 {
		return 0, windows.NTStatus(status)
	}
	defer procLsaFreeMemory.Call(uintptr(unsafe.Pointer(offset)))

	if *offset <= 0x100000 {
		return 0, fmt.Errorf("invalid POSIX offset %#x for domain %s", *offset, domain)
	}

	cached, _ := trustedOffsets.LoadOrStore(key, *offset)

	return cached.(uint32), nil
}

func accountOffset(account *windows.SID) (uint32, error) {
	// The caller has verified S-1-5-21-X-Y-Z-RID. Construct its domain SID.
	var domain *windows.SID

	err := windows.AllocateAndInitializeSid(
		&windows.SECURITY_NT_AUTHORITY,
		4,
		21,
		account.SubAuthority(1),
		account.SubAuthority(2),
		account.SubAuthority(3),
		0,
		0,
		0,
		0,
		&domain,
	)
	if err != nil {
		return 0, err
	}
	defer windows.FreeSid(domain)

	primary, primaryErr := getPrimaryDomainSID()
	if primary != nil && domain.Equals(primary) {
		return 0x100000, nil
	}

	local, localErr := getAccountDomainSID()
	if local != nil && domain.Equals(local) {
		return 0x30000, nil
	}

	if err := errors.Join(primaryErr, localErr); err != nil {
		return 0, err
	}

	if primary == nil {
		return 0, fmt.Errorf("unknown account domain %s", domain)
	}

	return trustedDomainOffset(domain)
}

func getRID(sid *windows.SID) (int, error) {
	if !isValidSid(sid) {
		return UnknownID, os.ErrInvalid
	}

	count := uint32(sid.SubAuthorityCount())
	if count == 0 {
		return UnknownID, fmt.Errorf("no subauthorities found for %q", sid.String())
	}

	return int(sid.SubAuthority(count - 1)), nil
}

// See https://cygwin.com/cygwin-ug-net/ntsec.html
func sidToPOSIXID(sid *windows.SID, group bool) (int, error) {
	if !isValidSid(sid) || sid.SubAuthorityCount() == 0 {
		return UnknownID, os.ErrInvalid
	}

	mappings, err := configuredSIDMappings()
	if err != nil {
		return UnknownID, err
	}

	if len(mappings) > 0 {
		if id, ok := mappings[sidMappingKey{sid.String(), group}]; ok {
			return posixID(0, id)
		}
	}

	return defaultSIDToPOSIXID(sid, accountOffset, getLogonSID)
}

func posixID(offset, rid uint32) (int, error) {
	if rid >= math.MaxUint32-offset || uint64(offset)+uint64(rid) > uint64(math.MaxInt) {
		return UnknownID, fmt.Errorf("POSIX ID out of range: %#x + %#x", offset, rid)
	}

	return int(offset + rid), nil
}

func defaultSIDToPOSIXID(
	sid *windows.SID,
	domainOffset func(*windows.SID) (uint32, error),
	logonSID func() (*windows.SID, error),
) (int, error) {
	authority := sid.IdentifierAuthority()
	count := sid.SubAuthorityCount()
	first := sid.SubAuthority(0)
	rid := sid.SubAuthority(uint32(count) - 1)

	switch authority {
	case windows.SECURITY_NT_AUTHORITY:
		switch {
		case count == 1 && knownPOSIXSID(sid):
			return posixID(0, rid)
		case count == 2 && first == 32:
			return posixID(0, rid)
		case count == 3 && first == 5:
			current, err := logonSID()
			if err != nil {
				return UnknownID, err
			}

			if current != nil && sid.Equals(current) {
				return 0xfff, nil
			}

			return 0xffe, nil
		case count == 5 && first == 21:
			offset, err := domainOffset(sid)
			if err != nil {
				return UnknownID, err
			}

			return posixID(offset, rid)
		case count == 2 && knownPOSIXSID(sid):
			return posixID(0x1000*first, rid)
		}
	case windows.SECURITY_MANDATORY_LABEL_AUTHORITY:
		if count == 1 {
			return posixID(0x60000, rid)
		}
	case windows.SECURITY_NULL_SID_AUTHORITY, windows.SECURITY_WORLD_SID_AUTHORITY:
		// Cygwin excludes NULL and Everyone from account lookup.
	default:
		if count == 1 && knownPOSIXSID(sid) {
			return posixID(0x10000+0x100*uint32(authority.Value[5]), rid)
		}
	}

	return UnknownID, fmt.Errorf("unsupported SID: %s", sid)
}

// Windows recognizes account SIDs separately from arbitrary values under the same authority.
func knownPOSIXSID(sid *windows.SID) bool {
	for kind := windows.WELL_KNOWN_SID_TYPE(windows.WinLocalSid); kind <= windows.WinBuiltinDeviceOwnersSid; kind++ {
		if sid.IsWellKnown(kind) {
			return true
		}
	}

	return false
}

func nameFromSID(sid *windows.SID) (string, error) {
	if !isValidSid(sid) {
		return "", os.ErrInvalid
	}

	name, domain, _, err := sid.LookupAccount("")
	if err != nil {
		return "", err
	}

	if domain != "" {
		name = domain + `\` + name
	}

	return name, nil
}

func getUserGroup(path string) (int, int, string, string, error) {
	owner, group, err := getFileOwnerAndGroupSIDs(path)
	if err != nil {
		return UnknownID, UnknownID, "", "", err
	}

	return ownershipFromSIDs(owner, group)
}

func ownershipFromSIDs(owner, group *windows.SID) (int, int, string, string, error) {
	uid, uidErr := sidToPOSIXID(owner, false)
	gid, gidErr := sidToPOSIXID(group, true)
	user, userErr := nameFromSID(owner)
	groupName, groupErr := nameFromSID(group)

	return uid, gid, user, groupName, errors.Join(uidErr, gidErr, userErr, groupErr)
}

func equalDomainSid(sid1, sid2 *windows.SID) (bool, error) {
	if sid1 == nil || sid2 == nil {
		return false, os.ErrInvalid
	}

	var equal int32

	r1, _, e1 := syscall.SyscallN(
		procEqualDomainSid.Addr(),
		uintptr(unsafe.Pointer(sid1)),
		uintptr(unsafe.Pointer(sid2)),
		uintptr(unsafe.Pointer(&equal)),
	)
	if r1 == 0 {
		if e1 != 0 {
			return false, error(e1)
		}

		return false, syscall.EINVAL
	}

	return equal != 0, nil
}

func isValidSid(sid *windows.SID) bool { return sid != nil && sid.IsValid() }

func lsaOpenPolicy(systemName *windows.NTUnicodeString, access uint32) (handle windows.Handle, err error) {
	var objectAttrs LSA_OBJECT_ATTRIBUTES

	r0, _, _ := procLsaOpenPolicy.Call(
		uintptr(unsafe.Pointer(systemName)),
		uintptr(unsafe.Pointer(&objectAttrs)),
		uintptr(access),
		uintptr(unsafe.Pointer(&handle)),
	)
	if r0 != 0 {
		return windows.InvalidHandle, fmt.Errorf("failed to open LSA policy: %w", windows.NTStatus(r0))
	}

	return handle, nil
}

func copySid(src *windows.SID) (*windows.SID, error) {
	if src == nil {
		return nil, os.ErrInvalid
	}

	return src.Copy()
}
