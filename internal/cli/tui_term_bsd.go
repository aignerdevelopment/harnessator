// Copyright 2026 Roland Aigner (https://www.aignerdevelopment.com)
// SPDX-License-Identifier: Apache-2.0

//go:build darwin || dragonfly || freebsd || netbsd || openbsd

package cli

import "golang.org/x/sys/unix"

func tuiTermGetReq() uint { return unix.TIOCGETA }
func tuiTermSetReq() uint { return unix.TIOCSETA }
