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
	"os"
	"strings"
	"unicode/utf8"
)

type tuiStyle struct{ seq string }

func (s tuiStyle) paint(text string) string {
	if s.seq == "" || text == "" {
		return text
	}
	return s.seq + text + "\x1b[0m"
}

// tuiTheme is the deliberately tiny renderer vocabulary: no external TUI
// package, only ANSI SGR attributes with 256/16/plain fallbacks.
type tuiTheme struct {
	ascii    bool
	title    tuiStyle
	accent   tuiStyle
	ok       tuiStyle
	warn     tuiStyle
	err      tuiStyle
	muted    tuiStyle
	bold     tuiStyle
	selected tuiStyle
	border   tuiStyle
	focus    tuiStyle
	key      tuiStyle
}

func tuiNewTheme() *tuiTheme {
	term := os.Getenv("TERM")
	ascii := os.Getenv("HARNESSATOR_ASCII") != "" || term == "dumb"
	noColor := os.Getenv("NO_COLOR") != "" || term == "dumb" || term == ""
	mode := 0
	if !noColor {
		mode = 1
		ct := strings.ToLower(os.Getenv("COLORTERM"))
		lt := strings.ToLower(term)
		if ct == "truecolor" || ct == "24bit" || strings.Contains(lt, "256") ||
			strings.Contains(lt, "kitty") || strings.Contains(lt, "alacritty") ||
			strings.Contains(lt, "ghostty") || strings.Contains(lt, "wezterm") {
			mode = 2
		}
	}
	return tuiNewThemeMode(mode, ascii)
}

// tuiNewThemeMode builds a deterministic theme for tests: mode 0 = no color,
// 1 = ANSI 16, 2 = ANSI 256.
func tuiNewThemeMode(mode int, ascii bool) *tuiTheme {
	t := &tuiTheme{ascii: ascii}
	seq := func(parts ...string) tuiStyle {
		var out []string
		for _, p := range parts {
			if p != "" {
				out = append(out, p)
			}
		}
		if len(out) == 0 {
			return tuiStyle{}
		}
		return tuiStyle{seq: "\x1b[" + strings.Join(out, ";") + "m"}
	}
	switch mode {
	case 2:
		t.title = seq("1", "38;5;39")
		t.accent = seq("38;5;39")
		t.ok = seq("38;5;42")
		t.warn = seq("38;5;214")
		t.err = seq("38;5;203")
		t.muted = seq("38;5;244")
		t.bold = seq("1")
		t.selected = seq("1", "7")
		t.border = seq("38;5;240")
		t.focus = seq("38;5;39")
		t.key = seq("1", "38;5;39")
	case 1:
		t.title = seq("1", "36")
		t.accent = seq("36")
		t.ok = seq("32")
		t.warn = seq("33")
		t.err = seq("31")
		t.muted = seq("2")
		t.bold = seq("1")
		t.selected = seq("1", "7")
		t.border = seq("2")
		t.focus = seq("36")
		t.key = seq("1", "36")
	default:
		t.title = seq("1")
		t.accent = seq("1")
		t.ok = seq("1")
		t.warn = seq("1")
		t.err = seq("1")
		t.muted = seq("2")
		t.bold = seq("1")
		t.selected = seq("1", "7")
		t.border = seq("2")
		t.focus = seq("1")
		t.key = seq("1")
	}
	return t
}

func (t *tuiTheme) glyphs() (tl, tr, bl, br, h, v, block, empty, dot, ring, filled, pointer string) {
	if t.ascii {
		return "+", "+", "+", "+", "-", "|", "#", ".", ".", "o", "*", ">"
	}
	return "╭", "╮", "╰", "╯", "─", "│", "█", "░", "·", "○", "●", "▸"
}

func tuiEscLen(s string) int {
	if len(s) == 0 || s[0] != 0x1b {
		return 0
	}
	if len(s) >= 2 && s[1] == '[' {
		i := 2
		for i < len(s) && !(s[i] >= 0x40 && s[i] <= 0x7e) {
			i++
		}
		if i < len(s) {
			i++
		}
		return i
	}
	return 1
}

func tuiRuneWidth(r rune) int {
	switch {
	case r == 0:
		return 0
	case r < 32 || (r >= 0x7f && r < 0xa0):
		return 0
	case r >= 0x0300 && r <= 0x036f:
		return 0
	case (r >= 0x1100 && r <= 0x115f) || (r >= 0x2e80 && r <= 0xa4cf) ||
		(r >= 0xac00 && r <= 0xd7a3) || (r >= 0xf900 && r <= 0xfaff) ||
		(r >= 0xfe30 && r <= 0xfe6f) || (r >= 0xff00 && r <= 0xff60) ||
		(r >= 0xffe0 && r <= 0xffe6) || (r >= 0x1f300 && r <= 0x1faff) ||
		(r >= 0x20000 && r <= 0x3fffd):
		return 2
	}
	return 1
}

func tuiVisibleWidth(s string) int {
	w := 0
	for i := 0; i < len(s); {
		if n := tuiEscLen(s[i:]); n > 0 {
			i += n
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			i++
			continue
		}
		w += tuiRuneWidth(r)
		i += size
	}
	return w
}

func tuiClip(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if tuiVisibleWidth(s) <= width {
		return s
	}
	var b strings.Builder
	used := 0
	styled := false
	for i := 0; i < len(s); {
		if n := tuiEscLen(s[i:]); n > 0 {
			b.WriteString(s[i : i+n])
			i += n
			styled = true
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			i++
			continue
		}
		rw := tuiRuneWidth(r)
		if used+rw > width {
			break
		}
		b.WriteString(s[i : i+size])
		used += rw
		i += size
	}
	if styled {
		b.WriteString("\x1b[0m")
	}
	return b.String()
}

func tuiPad(s string, width int) string {
	if width <= 0 {
		return ""
	}
	w := tuiVisibleWidth(s)
	if w > width {
		return tuiClip(s, width)
	}
	if w == width {
		return s
	}
	return s + strings.Repeat(" ", width-w)
}

func tuiPlainClip(s string, width int) string {
	if tuiVisibleWidth(s) <= width {
		return s
	}
	var b strings.Builder
	used := 0
	for _, r := range s {
		rw := tuiRuneWidth(r)
		if used+rw > width {
			break
		}
		b.WriteRune(r)
		used += rw
	}
	return b.String()
}

type tuiLineBuilder struct {
	width int
	used  int
	b     strings.Builder
}

func newTUILine(width int) *tuiLineBuilder {
	return &tuiLineBuilder{width: width}
}

func (l *tuiLineBuilder) add(s string) *tuiLineBuilder {
	if l.used >= l.width || s == "" {
		return l
	}
	rem := l.width - l.used
	if tuiVisibleWidth(s) > rem {
		s = tuiClip(s, rem)
	}
	l.b.WriteString(s)
	l.used += tuiVisibleWidth(s)
	return l
}

func (l *tuiLineBuilder) addStyled(st tuiStyle, text string) *tuiLineBuilder {
	if l.used >= l.width || text == "" {
		return l
	}
	rem := l.width - l.used
	if tuiVisibleWidth(text) > rem {
		text = tuiClip(text, rem)
	}
	l.b.WriteString(st.paint(text))
	l.used += tuiVisibleWidth(text)
	return l
}

func (l *tuiLineBuilder) addPlain(text string) *tuiLineBuilder {
	if l.used >= l.width || text == "" {
		return l
	}
	rem := l.width - l.used
	if tuiVisibleWidth(text) > rem {
		text = tuiClip(text, rem)
	}
	l.b.WriteString(text)
	l.used += tuiVisibleWidth(text)
	return l
}

func (l *tuiLineBuilder) spaces(n int) *tuiLineBuilder {
	if n <= 0 || l.used >= l.width {
		return l
	}
	if n > l.width-l.used {
		n = l.width - l.used
	}
	l.b.WriteString(strings.Repeat(" ", n))
	l.used += n
	return l
}

func (l *tuiLineBuilder) fill() *tuiLineBuilder {
	return l.spaces(l.width - l.used)
}

func (l *tuiLineBuilder) right(text string) *tuiLineBuilder {
	rw := tuiVisibleWidth(text)
	if rw == 0 {
		return l
	}
	if l.used+rw+1 > l.width {
		return l
	}
	l.spaces(l.width - l.used - rw)
	l.addPlain(text)
	return l
}

func (l *tuiLineBuilder) String() string {
	return tuiPad(l.b.String(), l.width)
}

// panel draws a single-line titled box of exact width and height.
func (t *tuiTheme) panel(width, height int, title string, body []string, focused bool) []string {
	if width < 4 || height < 3 {
		return nil
	}
	tl, tr, bl, br, h, v, _, _, _, _, _, _ := t.glyphs()
	bs := t.border
	if focused {
		bs = t.focus
	}
	inner := width - 2
	top := newTUILine(width)
	top.addStyled(bs, tl)
	if title != "" && inner >= 5 {
		tt := tuiPlainClip(title, inner-3)
		tw := tuiVisibleWidth(tt)
		rem := inner - 1 - (tw + 2)
		if rem < 0 {
			rem = 0
		}
		top.addStyled(bs, h)
		top.addStyled(t.title, " "+tt+" ")
		if rem > 0 {
			top.addStyled(bs, strings.Repeat(h, rem))
		}
		top.addStyled(bs, tr)
	} else {
		top.addStyled(bs, strings.Repeat(h, inner))
		top.addStyled(bs, tr)
	}
	lines := []string{top.String()}
	lineInner := width - 4
	for i := 0; i < height-2; i++ {
		content := ""
		if i < len(body) {
			content = body[i]
		}
		row := newTUILine(width)
		row.addStyled(bs, v)
		row.addPlain(" ")
		row.add(tuiPad(content, lineInner))
		row.addPlain(" ")
		row.addStyled(bs, v)
		lines = append(lines, row.String())
	}
	bottom := newTUILine(width)
	bottom.addStyled(bs, bl)
	bottom.addStyled(bs, strings.Repeat(h, inner))
	bottom.addStyled(bs, br)
	lines = append(lines, bottom.String())
	return lines
}

type tuiRegion struct {
	x1, y1, x2, y2 int // inclusive, zero-based
	action         string
}

type tuiFrame struct {
	width, height int
	lines         []string
	regions       []tuiRegion
}

func newTUIFrame(width, height int) *tuiFrame {
	blank := strings.Repeat(" ", width)
	f := &tuiFrame{width: width, height: height, lines: make([]string, height)}
	for i := range f.lines {
		f.lines[i] = blank
	}
	return f
}

func (f *tuiFrame) setRow(y int, line string) {
	if y < 0 || y >= f.height {
		return
	}
	f.lines[y] = tuiPad(line, f.width)
}

func (f *tuiFrame) addRegion(x1, y1, x2, y2 int, action string) {
	if x1 < 0 {
		x1 = 0
	}
	if y1 < 0 {
		y1 = 0
	}
	if x2 >= f.width {
		x2 = f.width - 1
	}
	if y2 >= f.height {
		y2 = f.height - 1
	}
	if x1 > x2 || y1 > y2 || action == "" {
		return
	}
	f.regions = append(f.regions, tuiRegion{x1: x1, y1: y1, x2: x2, y2: y2, action: action})
}

func (f *tuiFrame) actionAt(x, y int) (string, bool) {
	for i := len(f.regions) - 1; i >= 0; i-- {
		r := f.regions[i]
		if x >= r.x1 && x <= r.x2 && y >= r.y1 && y <= r.y2 {
			return r.action, true
		}
	}
	return "", false
}

// tuiWrapText wraps plain text to a display width, preserving explicit lines.
func tuiWrapText(text string, width int) []string {
	if width < 1 {
		width = 1
	}
	var out []string
	for _, para := range strings.Split(text, "\n") {
		if para == "" {
			out = append(out, "")
			continue
		}
		var cur strings.Builder
		used := 0
		for _, r := range para {
			rw := tuiRuneWidth(r)
			if used+rw > width && used > 0 {
				out = append(out, cur.String())
				cur.Reset()
				used = 0
			}
			cur.WriteRune(r)
			used += rw
		}
		out = append(out, cur.String())
	}
	return out
}

func tuiFrameString(f *tuiFrame) string {
	var b strings.Builder
	b.WriteString("\x1b[H")
	for i, line := range f.lines {
		if i > 0 {
			b.WriteString("\r\n")
		}
		b.WriteString(tuiPad(line, f.width))
	}
	b.WriteString("\x1b[0m")
	return b.String()
}

func tuiStripANSI(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if n := tuiEscLen(s[i:]); n > 0 {
			i += n
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}
