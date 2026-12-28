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

package cli

import (
	"io"
	"os"
	"strconv"
)

// tuiWantsInteractive reports whether the full-screen terminal UI should be
// used. Pipes, files and tests fall back to the line menu seam automatically;
// HARNESSATOR_TUI_PLAIN=1 forces the line menu on a real terminal.
func tuiWantsInteractive(stdin io.Reader, stdout io.Writer) (*os.File, *os.File, bool) {
	if os.Getenv("HARNESSATOR_TUI_PLAIN") != "" {
		return nil, nil, false
	}
	in, ok := stdin.(*os.File)
	if !ok {
		return nil, nil, false
	}
	out, ok := stdout.(*os.File)
	if !ok {
		return nil, nil, false
	}
	if !tuiTermIsTTY(in) || !tuiTermIsTTY(out) {
		return nil, nil, false
	}
	return in, out, true
}

func tuiSizeFallback() (int, int) {
	w, h := 80, 24
	if v, err := strconv.Atoi(os.Getenv("COLUMNS")); err == nil && v >= 20 {
		w = v
	}
	if v, err := strconv.Atoi(os.Getenv("LINES")); err == nil && v >= 5 {
		h = v
	}
	return w, h
}
