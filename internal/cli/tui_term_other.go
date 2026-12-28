// Copyright 2026 Roland Aigner (https://www.aignerdevelopment.com)
// SPDX-License-Identifier: Apache-2.0

//go:build !windows && !linux && !darwin && !dragonfly && !freebsd && !netbsd && !openbsd

package cli

import "os"

func tuiTermIsTTY(f *os.File) bool { return false }

func tuiTermEnter(in, out *os.File) (func(), error) { return nil, os.ErrInvalid }

func tuiTermSize(out *os.File) (int, int) { return tuiSizeFallback() }
