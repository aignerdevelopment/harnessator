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
	"strconv"
	"strings"
	"unicode/utf8"
)

// tuiEvent is the terminal-independent vocabulary shared by the input parser,
// the model (tests drive it directly) and the renderer.
type tuiEvent struct {
	kind  tuiEventKind
	key   string
	text  string
	mouse tuiMouse
}

type tuiEventKind int

const (
	tuiKeyEvent tuiEventKind = iota
	tuiMouseEvent
)

type tuiMouse struct {
	x, y   int // zero-based terminal cell
	button string
}

// tuiParseEvents decodes raw terminal bytes (UTF-8 keys + a practical subset
// of CSI/SS3 cursor, mouse and paging sequences). Incomplete trailing
// sequences stay in rest so split reads are lossless.
func tuiParseEvents(buf []byte) (events []tuiEvent, rest []byte, incomplete bool) {
	i := 0
	key := func(k, text string) {
		events = append(events, tuiEvent{kind: tuiKeyEvent, key: k, text: text})
	}
	mouse := func(x, y int, button string) {
		if x < 0 || y < 0 || button == "" {
			return
		}
		events = append(events, tuiEvent{kind: tuiMouseEvent, mouse: tuiMouse{x: x, y: y, button: button}})
	}
	for i < len(buf) {
		b := buf[i]
		switch {
		case b == 0x1b:
			if i+1 >= len(buf) {
				return events, buf[i:], true
			}
			switch buf[i+1] {
			case '[':
				if i+2 >= len(buf) {
					return events, buf[i:], true
				}
				if buf[i+2] == 'M' { // legacy X10 mouse: ESC [ M cb cx cy
					if i+6 > len(buf) {
						return events, buf[i:], true
					}
					cb := int(buf[i+3]) - 32
					cx := int(buf[i+4]) - 32
					cy := int(buf[i+5]) - 32
					mouse(cx-1, cy-1, tuiMouseButton(cb))
					i += 6
					continue
				}
				j := i + 2
				for j < len(buf) && (buf[j] < 0x40 || buf[j] > 0x7e) {
					j++
				}
				if j >= len(buf) {
					return events, buf[i:], true
				}
				body := string(buf[i+2 : j])
				final := buf[j]
				i = j + 1
				if strings.HasPrefix(body, "<") {
					parts := strings.Split(body[1:], ";")
					if len(parts) == 3 {
						btn, _ := strconv.Atoi(parts[0])
						x, _ := strconv.Atoi(parts[1])
						y, _ := strconv.Atoi(parts[2])
						if btn >= 64 {
							switch btn & 3 {
							case 0:
								mouse(x-1, y-1, "wheelup")
							case 1:
								mouse(x-1, y-1, "wheeldown")
							}
						} else if btn&3 == 0 && final == 'M' {
							mouse(x-1, y-1, "left")
						}
					}
					continue
				}
				switch final {
				case 'A':
					key("up", "")
				case 'B':
					key("down", "")
				case 'C':
					key("right", "")
				case 'D':
					key("left", "")
				case 'H':
					key("home", "")
				case 'F':
					key("end", "")
				case 'Z':
					key("backtab", "")
				case '~':
					code, _, _ := strings.Cut(body, ";")
					switch code {
					case "1", "7":
						key("home", "")
					case "4", "8":
						key("end", "")
					case "3":
						key("delete", "")
					case "5":
						key("pgup", "")
					case "6":
						key("pgdown", "")
					}
				}
			case 'O':
				if i+2 >= len(buf) {
					return events, buf[i:], true
				}
				switch buf[i+2] {
				case 'A':
					key("up", "")
				case 'B':
					key("down", "")
				case 'C':
					key("right", "")
				case 'D':
					key("left", "")
				case 'H':
					key("home", "")
				case 'F':
					key("end", "")
				}
				i += 3
			default:
				key("esc", "")
				i++
			}
		case b == '\r' || b == '\n':
			key("enter", "")
			i++
		case b == '\t':
			key("tab", "")
			i++
		case b == 0x7f || b == 0x08:
			key("backspace", "")
			i++
		case b == 0x03:
			key("ctrl+c", "")
			i++
		case b == 0x15:
			key("ctrl+u", "")
			i++
		case b == ' ':
			key("space", " ")
			i++
		case b < 0x20:
			i++
		default:
			if !utf8.FullRune(buf[i:]) {
				return events, buf[i:], true
			}
			r, size := utf8.DecodeRune(buf[i:])
			if r == utf8.RuneError && size == 1 {
				i++
				continue
			}
			key(string(r), string(r))
			i += size
		}
	}
	return events, nil, false
}

func tuiMouseButton(cb int) string {
	if cb&64 != 0 {
		switch cb & 3 {
		case 0:
			return "wheelup"
		case 1:
			return "wheeldown"
		}
		return ""
	}
	if cb&3 == 0 {
		return "left"
	}
	return ""
}
