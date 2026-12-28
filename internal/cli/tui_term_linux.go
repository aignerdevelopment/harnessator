// Copyright 2026 Roland Aigner (https://www.aignerdevelopment.com)
// SPDX-License-Identifier: Apache-2.0

//go:build linux

package cli

import "golang.org/x/sys/unix"

func tuiTermGetReq() uint { return unix.TCGETS }
func tuiTermSetReq() uint { return unix.TCSETS }
