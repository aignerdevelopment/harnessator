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
	"context"
	"io"
	"os"
	"time"
)

// runTUIInteractive owns the full-screen terminal loop: raw input, alternate
// screen, ANSI mouse reporting and the model/action event pump. It returns
// used=false when the terminal cannot be switched to raw mode, leaving the
// caller free to fall back to the line menu.
func runTUIInteractive(in, out *os.File, cfg string) (int, bool) {
	restore, err := tuiTermEnter(in, out)
	if err != nil {
		return 0, false
	}
	defer restore()
	fprint := func(s string) { _, _ = io.WriteString(out, s) }
	fprint("\x1b[?1049h\x1b[?25l\x1b[?1000h\x1b[?1006h\x1b[2J\x1b[H")
	defer fprint("\x1b[?1006l\x1b[?1000l\x1b[?25h\x1b[?1049l")
	fprint("\x1b[2m loading project state…\x1b[0m")

	m := newTUIModel(cfg)
	m.width, m.height = tuiTermSize(out)
	m.clampCursors()
	draw := func() {
		f := m.renderFrame()
		fprint("\x1b[?2026h" + tuiFrameString(f) + "\x1b[?2026l")
	}
	draw()

	chunks := make(chan []byte, 16)
	go func() {
		buf := make([]byte, 512)
		for {
			n, err := in.Read(buf)
			if n > 0 {
				cp := append([]byte(nil), buf[:n]...)
				chunks <- cp
			}
			if err != nil {
				close(chunks)
				return
			}
		}
	}()

	done := make(chan tuiActionResult, 2)
	startJob := func(job *tuiJob) {
		if job == nil {
			return
		}
		loader := m.loadState
		projectCfg := m.cfg
		go func() {
			ctx := context.Background()
			text, jobErr := job.fn(ctx)
			var st *tuiState
			if loader != nil {
				st = loader(ctx, projectCfg)
			}
			done <- tuiActionResult{label: job.label, cmd: job.cmd, cmds: job.cmds, output: text, err: jobErr, state: st}
		}()
	}
	handleEvents := func(events []tuiEvent) bool {
		for _, ev := range events {
			job := m.handleEvent(ev)
			if job != nil {
				startJob(job)
			}
			if m.quit {
				return true
			}
		}
		return false
	}

	var pending []byte
	var escTimer <-chan time.Time
	ticker := time.NewTicker(150 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case chunk, ok := <-chunks:
			if !ok {
				return 0, true
			}
			pending = append(pending, chunk...)
			events, rest, incomplete := tuiParseEvents(pending)
			pending = rest
			if incomplete && len(pending) > 0 {
				escTimer = time.After(40 * time.Millisecond)
			} else {
				escTimer = nil
			}
			if handleEvents(events) {
				return 0, true
			}
			draw()
		case <-escTimer:
			escTimer = nil
			if len(pending) > 0 {
				// A lone ESC is the Escape key; flush malformed/incomplete
				// fragments without stalling the UI.
				if pending[0] == 0x1b {
					pending = pending[1:]
					if m.handleEvent(tuiEvent{kind: tuiKeyEvent, key: "esc"}) != nil {
						// esc never launches a job; keep the branch explicit.
					}
				} else {
					pending = pending[1:]
				}
				events, rest, incomplete := tuiParseEvents(pending)
				pending = rest
				if handleEvents(events) {
					return 0, true
				}
				if incomplete && len(pending) > 0 {
					escTimer = time.After(40 * time.Millisecond)
				}
				draw()
			}
		case res := <-done:
			m.finishAction(res)
			draw()
			if m.quit {
				return 0, true
			}
		case <-ticker.C:
			nw, nh := tuiTermSize(out)
			changed := false
			if nw > 0 && nh > 0 && (nw != m.width || nh != m.height) {
				m.width, m.height = nw, nh
				m.clampCursors()
				changed = true
			}
			if m.busy {
				m.spin++
				changed = true
			}
			if changed {
				draw()
			}
		}
	}
}
