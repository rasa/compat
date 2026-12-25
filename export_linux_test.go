// SPDX-FileCopyrightText: Copyright © 2026 Ross Smith II <ross@smithii.com>
// SPDX-License-Identifier: MIT

//go:build linux && !tinygo

package compat //nolint:testpackage // need to expose to the test suite

var BirthAttribute = birthAttribute

var StatfsMagic = statfsMagic
