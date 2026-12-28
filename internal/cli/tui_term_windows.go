// Copyright 2026 Roland Aigner (https://www.aignerdevelopment.com)
// SPDX-License-Identifier: Apache-2.0
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

//go:build windows

package cli

import (
	"os"

	"golang.org/x/sys/windows"
)

func tuiTermIsTTY(f *os.File) bool {
	var mode uint32
	return windows.GetConsoleMode(windows.Handle(f.Fd()), &mode) == nil
}

// tuiTermEnter switches the Windows console to raw input plus virtual
// terminal sequences (the same escape grammar the POSIX path consumes).
func tuiTermEnter(in, out *os.File) (func(), error) {
	hin := windows.Handle(in.Fd())
	hout := windows.Handle(out.Fd())
	var inMode, outMode uint32
	if err := windows.GetConsoleMode(hin, &inMode); err != nil {
		return nil, err
	}
	if err := windows.GetConsoleMode(hout, &outMode); err != nil {
		return nil, err
	}
	rawIn := inMode &^ (windows.ENABLE_ECHO_INPUT | windows.ENABLE_LINE_INPUT | windows.ENABLE_PROCESSED_INPUT)
	rawIn |= windows.ENABLE_VIRTUAL_TERMINAL_INPUT
	rawOut := outMode | windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING | windows.ENABLE_PROCESSED_OUTPUT
	if err := windows.SetConsoleMode(hin, rawIn); err != nil {
		return nil, err
	}
	if err := windows.SetConsoleMode(hout, rawOut); err != nil {
		_ = windows.SetConsoleMode(hin, inMode)
		return nil, err
	}
	return func() {
		_ = windows.SetConsoleMode(hin, inMode)
		_ = windows.SetConsoleMode(hout, outMode)
	}, nil
}

func tuiTermSize(out *os.File) (int, int) {
	var info windows.ConsoleScreenBufferInfo
	if err := windows.GetConsoleScreenBufferInfo(windows.Handle(out.Fd()), &info); err == nil {
		w := int(info.Window.Right-info.Window.Left) + 1
		h := int(info.Window.Bottom-info.Window.Top) + 1
		if w > 0 && h > 0 {
			return w, h
		}
	}
	return tuiSizeFallback()
}
