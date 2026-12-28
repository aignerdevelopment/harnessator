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
	"fmt"
	"strings"
)

func (m *tuiModel) renderFrame() *tuiFrame {
	f := m.buildFrame()
	m.regions = f.regions
	return f
}

func (m *tuiModel) buildFrame() *tuiFrame {
	w, h := m.width, m.height
	if w < 20 {
		w = 20
	}
	if h < 5 {
		h = 5
	}
	f := newTUIFrame(w, h)
	if w < 56 || h < 16 {
		m.renderCompact(f)
		if m.modal != nil {
			m.renderModal(f)
		}
		return f
	}
	m.renderHeader(f)
	m.renderTabs(f)
	bodyH := h - 4
	switch m.view {
	case tuiViewDashboard:
		m.renderDashboard(f, 3, bodyH)
	case tuiViewComponents:
		m.renderComponents(f, 3, bodyH)
	case tuiViewSources:
		m.renderSources(f, 3, bodyH)
	case tuiViewActivity:
		m.renderActivity(f, 3, bodyH)
	}
	m.renderFooter(f)
	if m.modal != nil {
		m.renderModal(f)
	}
	return f
}

func (m *tuiModel) st() *tuiState {
	if m.state == nil {
		return &tuiState{}
	}
	return m.state
}

func (m *tuiModel) renderCompact(f *tuiFrame) {
	t := m.theme
	w := f.width
	l := newTUILine(w)
	l.addStyled(t.title, " harnessator")
	if m.state != nil {
		l.addStyled(t.muted, " · ").addStyled(t.bold, m.state.ProjectName)
	}
	f.setRow(0, l.String())
	msg := fmt.Sprintf("terminal too small — need 56×16 (now %d×%d)", f.width, f.height)
	mid := newTUILine(w)
	if w > len(msg)+2 {
		mid.spaces((w-tuiVisibleWidth(msg))/2).addStyled(t.warn, msg)
	} else {
		mid.addStyled(t.warn, msg)
	}
	f.setRow(2, mid.String())
	fl := newTUILine(w)
	fl.addStyled(t.muted, " q quit")
	f.setRow(f.height-1, fl.String())
}

func (m *tuiModel) renderHeader(f *tuiFrame) {
	t := m.theme
	st := m.st()
	w := f.width

	l := newTUILine(w)
	l.addStyled(t.title, " harnessator")
	l.addStyled(t.muted, " · ")
	name := st.ProjectName
	if name == "" {
		name = "project"
	}
	l.addStyled(t.bold, name)
	if st.Branch != "" {
		rl := newTUILine(w)
		rl.addStyled(t.accent, st.Branch)
		if st.Dirty {
			rl.addStyled(t.warn, "*")
		}
		right := rl.b.String()
		if l.used+rl.used+1 <= w {
			l.spaces(w - l.used - rl.used)
			l.add(right)
		}
	}
	f.setRow(0, l.String())

	chips := newTUILine(w)
	chips.addPlain(" ")
	started := false
	sep := func() {
		if started {
			chips.addStyled(t.muted, "  ·  ")
		}
		started = true
	}
	sep()
	switch {
	case st.LockFresh:
		chips.addStyled(t.ok, "● lock current")
	case !st.LockHas:
		chips.addStyled(t.err, "● no lock")
	default:
		chips.addStyled(t.warn, "● lock STALE")
	}
	if st.ProviderName != "" {
		sep()
		chips.addStyled(t.accent, "◆ provider "+st.ProviderName)
	}
	if len(st.Targets) > 0 {
		sep()
		chips.addStyled(t.muted, "targets ")
		chips.addPlain(strings.Join(st.Targets, ","))
	}
	if len(st.Dev) > 0 {
		sep()
		chips.addStyled(t.accent, fmt.Sprintf("dev %d", len(st.Dev)))
	}
	if len(st.Warnings) > 0 {
		sep()
		warning := "⚠"
		if t.ascii {
			warning = "!"
		}
		chips.addStyled(t.warn, fmt.Sprintf("%s %d warning(s)", warning, len(st.Warnings)))
	}
	if st.DoctorCount > 0 {
		sep()
		chips.addStyled(t.warn, fmt.Sprintf("doctor %d", st.DoctorCount))
	}
	f.setRow(1, chips.String())
}

func (m *tuiModel) renderTabs(f *tuiFrame) {
	t := m.theme
	st := m.st()
	w := f.width
	labels := []string{
		"Dashboard",
		fmt.Sprintf("Components (%d)", len(st.Items)),
		fmt.Sprintf("Sources (%d)", len(st.Sources)),
		fmt.Sprintf("Activity (%d)", len(m.activity)),
	}
	l := newTUILine(w)
	l.addPlain(" ")
	for i, label := range labels {
		txt := " " + label + " "
		x1 := l.used
		if tuiView(i) == m.view {
			l.addStyled(t.selected, txt)
		} else {
			l.addStyled(t.muted, txt)
		}
		f.addRegion(x1, 2, l.used-1, 2, fmt.Sprintf("tab:%d", i))
		l.addPlain(" ")
	}
	f.setRow(2, l.String())
}

func (m *tuiModel) renderFooter(f *tuiFrame) {
	t := m.theme
	w := f.width
	y := f.height - 1
	l := newTUILine(w)
	switch {
	case m.filterMode:
		l.addStyled(t.accent, " filter: ")
		l.addStyled(t.bold, m.filter)
		l.addStyled(t.accent, "█")
		l.addStyled(t.muted, "  enter apply · esc cancel · ctrl+u clear")
	case m.busy:
		frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
		if t.ascii {
			frames = []string{"|", "/", "-", "\\"}
		}
		sp := frames[m.spin%len(frames)]
		l.addStyled(t.accent, " "+sp+" ")
		l.addStyled(t.bold, m.actionLabel)
		l.addStyled(t.accent, "…")
		l.addStyled(t.muted, "  working · ctrl+c quit")
	case m.notice != "":
		style := t.accent
		switch m.noticeKind {
		case tuiNoticeOK:
			style = t.ok
		case tuiNoticeWarn:
			style = t.warn
		case tuiNoticeErr:
			style = t.err
		}
		l.addPlain(" ")
		l.addStyled(style, m.notice)
	default:
		keys := ""
		switch m.view {
		case tuiViewDashboard:
			keys = " ↑↓ select · enter run · s/u/v/d/S actions · ? help · q quit"
		case tuiViewComponents:
			keys = " space toggle · a apply · enter why · / filter · ←→ views · ? help · q quit"
		case tuiViewSources:
			keys = " a add source · ↑↓ select · ←→ views · ? help · q quit"
		case tuiViewActivity:
			keys = " ↑↓ scroll · pgup/pgdn page · ←→ views · ? help · q quit"
		}
		l.addStyled(t.muted, keys)
	}
	f.setRow(y, l.String())
}

func (m *tuiModel) catalogItems() (enabled, skipped []tuiItem) {
	st := m.st()
	for _, it := range st.Items {
		if it.Skipped {
			skipped = append(skipped, it)
		} else {
			enabled = append(enabled, it)
		}
	}
	return enabled, skipped
}

func (m *tuiModel) planBody(width, height int) []string {
	t := m.theme
	st := m.st()
	innerW, innerH := width-4, height-2
	_, _, _, _, _, _, block, empty, _, _, _, _ := t.glyphs()
	var lines []string
	type row struct {
		cat   string
		count int
	}
	var rows []row
	maxCount := 0
	for _, cat := range catOrder {
		if n := st.Counts[cat]; n > 0 {
			rows = append(rows, row{cat, n})
			if n > maxCount {
				maxCount = n
			}
		}
	}
	if len(rows) == 0 {
		lines = append(lines, t.muted.paint("no components enabled"))
		return lines
	}
	summary := fmt.Sprintf("%d enabled · %d skipped", len(st.Items)-st.Skipped, st.Skipped)
	avail := innerH
	if avail >= 2 {
		avail = innerH - 1
	}
	if len(rows) > avail {
		rows = rows[:avail]
		if len(rows) > 0 {
			rows = append(rows[:len(rows)-1], row{"…", -1})
		}
	}
	for _, r := range rows {
		if r.count < 0 {
			lines = append(lines, t.muted.paint("… more categories"))
			continue
		}
		label := tuiPad(r.cat, 9)
		if innerW < 18 {
			lb := newTUILine(innerW)
			lb.addStyled(t.muted, label)
			lb.addStyled(t.accent, fmt.Sprintf("%d", r.count))
			lines = append(lines, lb.String())
			continue
		}
		barW := innerW - 9 - 1 - 1 - 3
		if barW < 4 {
			barW = 4
		}
		filled := (r.count*barW + maxCount/2) / maxCount
		if filled < 1 {
			filled = 1
		}
		if filled > barW {
			filled = barW
		}
		lb := newTUILine(innerW)
		lb.addStyled(t.muted, label)
		lb.addPlain(" ")
		lb.addStyled(t.accent, strings.Repeat(block, filled))
		lb.addStyled(t.border, strings.Repeat(empty, barW-filled))
		lb.addPlain(" ")
		lb.addStyled(t.bold, fmt.Sprintf("%3d", r.count))
		lines = append(lines, lb.String())
	}
	if innerH >= 2 {
		for len(lines) < innerH-1 {
			lines = append(lines, "")
		}
		lines = append(lines, t.muted.paint(summary))
	}
	if len(lines) > innerH {
		lines = lines[:innerH]
	}
	return lines
}

func tuiCatShort(cat string) string {
	switch cat {
	case "workflow":
		return "flow"
	case "provider":
		return "prov"
	default:
		return cat
	}
}

func (m *tuiModel) targetsBody(width, height int) []string {
	t := m.theme
	st := m.st()
	innerW, innerH := width-4, height-2
	_, _, _, _, _, _, _, _, dot, _, filled, _ := t.glyphs()
	enabled, _ := m.catalogItems()
	if len(st.Targets) == 0 {
		return []string{t.muted.paint("no targets configured")}
	}
	var cats []string
	for _, cat := range catOrder {
		if st.Counts[cat] > 0 {
			cats = append(cats, cat)
		}
	}
	if len(cats) == 0 {
		return []string{t.muted.paint("no enabled components")}
	}
	targetW := 2
	for _, tg := range st.Targets {
		if len(tg)+2 > targetW {
			targetW = len(tg) + 2
		}
	}
	if targetW > 12 {
		targetW = 12
	}
	const colW = 7
	maxCols := (innerW - targetW) / colW
	if maxCols < 1 {
		// Too narrow for a matrix: show per-target totals instead.
		for _, tg := range st.Targets {
			n := 0
			for _, it := range enabled {
				if tuiTargetMatches(it, tg) {
					n++
				}
			}
			lb := newTUILine(innerW)
			lb.addStyled(t.bold, tuiPad(tuiPlainClip(tg, innerW-6), innerW-5))
			lb.addStyled(t.muted, fmt.Sprintf("%4d", n))
			lines := []string{lb.String()}
			if len(lines) > innerH {
				lines = lines[:innerH]
			}
			return lines
		}
		return nil
	}
	if len(cats) > maxCols {
		cats = cats[:maxCols]
	}
	lines := make([]string, 0, innerH)
	hdr := newTUILine(innerW)
	hdr.addStyled(t.muted, tuiPad("target", targetW))
	for _, cat := range cats {
		hdr.addStyled(t.muted, tuiPad(tuiPlainClip(tuiCatShort(cat), colW-1)+" ", colW))
	}
	lines = append(lines, hdr.String())
	for _, tg := range st.Targets {
		if len(lines) >= innerH-1 && len(st.Targets) > 1 {
			break
		}
		row := newTUILine(innerW)
		row.addStyled(t.bold, tuiPad(tuiPlainClip(tg, targetW-1), targetW))
		for _, cat := range cats {
			n := 0
			for _, it := range enabled {
				if it.Category == cat && tuiTargetMatches(it, tg) {
					n++
				}
			}
			if n > 0 {
				row.addStyled(t.ok, filled)
			} else {
				row.addStyled(t.border, dot)
			}
			row.addPlain(strings.Repeat(" ", colW-1))
		}
		lines = append(lines, row.String())
	}
	if len(lines)+1 <= innerH {
		for len(lines) < innerH-1 {
			lines = append(lines, "")
		}
		lines = append(lines, t.muted.paint(filled+" present  "+dot+" none"))
	}
	if len(lines) > innerH {
		lines = lines[:innerH]
	}
	return lines
}

func tuiTargetMatches(it tuiItem, target string) bool {
	if len(it.Targets) == 0 {
		return true
	}
	for _, tg := range it.Targets {
		if tg == target {
			return true
		}
	}
	return false
}

func (m *tuiModel) actionsBody(width, height int) []string {
	t := m.theme
	st := m.st()
	innerW, innerH := width-4, height-2
	_, _, _, _, _, _, _, _, _, _, _, pointer := t.glyphs()
	var lines []string
	for i, a := range tuiActions {
		if len(lines) >= innerH {
			break
		}
		hint := a.hint
		switch a.key {
		case "s":
			switch {
			case st.LockFresh:
				hint = "current"
			case !st.LockHas:
				hint = "no lock"
			default:
				hint = "STALE"
			}
		case "u":
			hint = "review"
		case "v":
			hint = "check"
		case "d":
			if st.DoctorCount > 0 {
				hint = fmt.Sprintf("%d issues", st.DoctorCount)
			} else {
				hint = "all good"
			}
		case "S":
			hint = "new binary"
		}
		if i == m.actionCursor {
			content := pointer + " [" + a.key + "] " + a.label + "  " + hint
			lines = append(lines, t.selected.paint(tuiPad(tuiPlainClip(content, innerW), innerW)))
			continue
		}
		lb := newTUILine(innerW)
		lb.addStyled(t.muted, " ").addPlain(" ")
		lb.addStyled(t.key, "["+a.key+"]")
		lb.addPlain(" ")
		lb.addStyled(t.bold, a.label)
		lb.addPlain("  ")
		lb.addStyled(t.muted, hint)
		lines = append(lines, lb.String())
	}
	return lines
}

func (m *tuiModel) activityWrapped(width int) []string {
	if width < 8 {
		width = 8
	}
	var out []string
	for _, raw := range m.activity {
		out = append(out, tuiWrapText(raw, width)...)
	}
	return out
}

func (m *tuiModel) activityStyled(width int) []string {
	t := m.theme
	if width < 8 {
		width = 8
	}
	var out []string
	for _, raw := range m.activity {
		st := tuiStyle{}
		switch {
		case strings.HasPrefix(raw, "$ "):
			st = t.accent
		case strings.HasPrefix(raw, "✓ "):
			st = t.ok
		case strings.HasPrefix(raw, "✗ "), strings.HasPrefix(raw, "state error"):
			st = t.err
		case raw == "harnessator tui · ready":
			st = t.muted
		}
		for _, ln := range tuiWrapText(raw, width) {
			out = append(out, st.paint(ln))
		}
	}
	return out
}

func (m *tuiModel) sliceActivity(all []string, visible int) []string {
	if visible < 1 {
		visible = 1
	}
	if len(all) <= visible {
		return all
	}
	if m.activityScroll <= 0 {
		return all[len(all)-visible:]
	}
	end := len(all) - m.activityScroll
	if end > len(all) {
		end = len(all)
	}
	if end < visible {
		end = visible
	}
	start := end - visible
	if start < 0 {
		start = 0
	}
	return all[start:end]
}

func (m *tuiModel) dashboardActivityBody(width, height int) []string {
	innerW, innerH := width-4, height-2
	lines := m.activityStyled(innerW)
	if len(lines) == 0 {
		return []string{m.theme.muted.paint("no activity yet")}
	}
	return m.sliceActivity(lines, innerH)
}

func (m *tuiModel) renderDashboard(f *tuiFrame, y, bodyH int) {
	t := m.theme
	w := f.width
	if bodyH < 4 {
		return
	}
	if w >= 76 && bodyH >= 8 {
		leftW := w * 36 / 100
		if leftW < 26 {
			leftW = 26
		}
		if leftW > 44 {
			leftW = 44
		}
		if leftW > w-24 {
			leftW = w - 24
		}
		rightW := w - leftW
		row1H := bodyH / 2
		if row1H < 5 {
			row1H = 5
		}
		if row1H > bodyH-4 {
			row1H = bodyH - 4
		}
		row2H := bodyH - row1H
		plan := t.panel(leftW, row1H, "Plan", m.planBody(leftW, row1H), true)
		targets := t.panel(rightW, row1H, "Targets", m.targetsBody(rightW, row1H), false)
		actions := t.panel(leftW, row2H, "Actions", m.actionsBody(leftW, row2H), false)
		activity := t.panel(rightW, row2H, "Activity", m.dashboardActivityBody(rightW, row2H), false)
		for i := 0; i < row1H; i++ {
			f.setRow(y+i, plan[i]+targets[i])
		}
		for i := 0; i < row2H; i++ {
			f.setRow(y+row1H+i, actions[i]+activity[i])
		}
		// Clickable actions rows and wheel regions. Panel regions first so
		// row regions appended later win in the reverse hit test.
		f.addRegion(0, y+row1H, leftW-1, y+bodyH-1, "panel:actions")
		f.addRegion(leftW, y+row1H, w-1, y+bodyH-1, "panel:activity")
		for i := range tuiActions {
			rowY := y + row1H + 1 + i
			if rowY >= y+bodyH-1 {
				break
			}
			f.addRegion(1, rowY, leftW-2, rowY, "action:"+tuiActions[i].key)
		}
		return
	}
	// Narrow/stacked fallback.
	planH := bodyH / 2
	if planH < 4 {
		planH = 4
	}
	actH := bodyH - planH
	plan := t.panel(w, planH, "Plan", m.planBody(w, planH), true)
	actions := t.panel(w, actH, "Actions", m.actionsBody(w, actH), false)
	for i := 0; i < planH; i++ {
		f.setRow(y+i, plan[i])
	}
	for i := 0; i < actH; i++ {
		f.setRow(y+planH+i, actions[i])
	}
	f.addRegion(0, y+planH, w-1, y+bodyH-1, "panel:actions")
	for i := range tuiActions {
		rowY := y + planH + 1 + i
		if rowY >= y+bodyH-1 {
			break
		}
		f.addRegion(1, rowY, w-2, rowY, "action:"+tuiActions[i].key)
	}
}

func tuiWindow(cursor, length, visible int) int {
	if visible < 1 {
		visible = 1
	}
	if length <= visible {
		return 0
	}
	start := cursor - visible + 1
	if start < 0 {
		start = 0
	}
	if start > length-visible {
		start = length - visible
	}
	return start
}

func (m *tuiModel) renderComponents(f *tuiFrame, y, bodyH int) {
	t := m.theme
	w := f.width
	leftW := w * 44 / 100
	if leftW < 30 {
		leftW = 30
	}
	if leftW > w-24 {
		leftW = w - 24
	}
	rightW := w - leftW
	if w < 76 {
		leftW = w
		rightW = 0
	}
	items := m.filteredItems()
	title := fmt.Sprintf("Components (%d)", len(items))
	if len(m.pending) > 0 {
		title += fmt.Sprintf(" · %d pending", len(m.pending))
	}
	if m.filter != "" || m.filterMode {
		title += fmt.Sprintf(" — filter: %s", m.filter)
	}
	if rightW == 0 {
		listH := bodyH / 2
		if listH < 5 {
			listH = 5
		}
		detailH := bodyH - listH
		left := t.panel(leftW, listH, title, m.componentsListBody(leftW, listH), true)
		right := t.panel(w, detailH, "Detail", m.componentDetailBody(w, detailH), false)
		for i := 0; i < listH; i++ {
			f.setRow(y+i, left[i])
		}
		for i := 0; i < detailH; i++ {
			f.setRow(y+listH+i, right[i])
		}
		m.componentsListRegions(f, 0, y, leftW, listH, items)
		return
	}
	left := t.panel(leftW, bodyH, title, m.componentsListBody(leftW, bodyH), true)
	right := t.panel(rightW, bodyH, "Detail", m.componentDetailBody(rightW, bodyH), false)
	for i := 0; i < bodyH; i++ {
		f.setRow(y+i, left[i]+right[i])
	}
	m.componentsListRegions(f, 0, y, leftW, bodyH, items)
	f.addRegion(leftW, y, w-1, y+bodyH-1, "panel:detail")
}

func (m *tuiModel) componentsListRegions(f *tuiFrame, x, y, width, height int, items []tuiItem) {
	f.addRegion(x, y, x+width-1, y+height-1, "panel:list")
	innerH := height - 2
	filterRows := 0
	if m.filterMode || m.filter != "" {
		filterRows = 1
	}
	visible := innerH - filterRows
	if visible < 1 {
		visible = 1
	}
	start := tuiWindow(m.itemCursor, len(items), visible)
	for r := 0; r < visible && start+r < len(items); r++ {
		rowY := y + 1 + filterRows + r
		f.addRegion(x+1, rowY, x+width-2, rowY, fmt.Sprintf("item:%d", start+r))
	}
}

func (m *tuiModel) componentsListBody(width, height int) []string {
	t := m.theme
	_, _, _, _, _, _, _, _, _, ring, filled, pointer := t.glyphs()
	innerW, innerH := width-4, height-2
	items := m.filteredItems()
	var body []string
	filterRows := 0
	if m.filterMode || m.filter != "" {
		lb := newTUILine(innerW)
		if m.filterMode {
			lb.addStyled(t.accent, "filter: ")
			lb.addStyled(t.bold, m.filter)
			lb.addStyled(t.accent, "█")
		} else {
			lb.addStyled(t.muted, "filter: "+m.filter)
		}
		body = append(body, lb.String())
		filterRows = 1
	}
	visible := innerH - filterRows
	if visible < 1 {
		visible = 1
	}
	if len(items) == 0 {
		body = append(body, t.muted.paint("no matching components"))
		return body
	}
	start := tuiWindow(m.itemCursor, len(items), visible)
	for r := 0; r < visible && start+r < len(items); r++ {
		idx := start + r
		it := items[idx]
		active, pending := m.itemPending(it)
		mark := filled
		markStyle := t.ok
		if !active {
			mark = ring
			markStyle = t.warn
		}
		if pending {
			if active {
				mark = "+"
				markStyle = t.ok
			} else {
				mark = "-"
				markStyle = t.warn
			}
		}
		ptr := " "
		if idx == m.itemCursor {
			ptr = pointer
		}
		if idx == m.itemCursor {
			content := ptr + " " + mark + " " + it.Category + "/" + it.ID + "  " + it.Source
			body = append(body, t.selected.paint(tuiPad(tuiPlainClip(content, innerW), innerW)))
			continue
		}
		lb := newTUILine(innerW)
		lb.addStyled(t.accent, ptr).addPlain(" ")
		lb.addStyled(markStyle, mark).addPlain(" ")
		lb.addStyled(t.accent, it.Category+"/"+it.ID)
		lb.addStyled(t.muted, "  "+it.Source)
		body = append(body, lb.String())
	}
	return body
}

func fieldLines(width int, label, value string) []string {
	if width < 11 {
		return []string{value}
	}
	const labelW = 10
	wrapW := width - labelW
	var out []string
	parts := tuiWrapText(value, wrapW)
	if len(parts) == 0 {
		parts = []string{""}
	}
	for i, p := range parts {
		prefix := strings.Repeat(" ", labelW)
		if i == 0 {
			prefix = tuiPad(label, labelW)
		}
		out = append(out, prefix+p)
	}
	return out
}

func (m *tuiModel) componentDetailBody(width, height int) []string {
	t := m.theme
	innerW := width - 4
	it, ok := m.selectedItem()
	if !ok {
		return []string{t.muted.paint("select a component on the left")}
	}
	var body []string
	status := "enabled"
	if it.Skipped {
		status = "skipped: " + it.SkipReason
	}
	if active, pending := m.itemPending(it); pending {
		if active {
			status = "pending enable (currently skipped)"
		} else {
			status = "pending disable (currently enabled)"
		}
	}
	targets := strings.Join(it.Targets, ", ")
	if targets == "" {
		targets = "all targets"
	}
	tags := strings.Join(it.Tags, ", ")
	if tags == "" {
		tags = "—"
	}
	path := it.Path
	if path == "" {
		path = "—"
	}
	desc := it.Desc
	if desc == "" {
		desc = "—"
	}
	rows := [][2]string{
		{"id:", it.Ref},
		{"source:", it.Source},
		{"category:", it.Category},
		{"status:", status},
		{"reason:", it.Reason},
		{"desc:", desc},
		{"targets:", targets},
		{"tags:", tags},
		{"path:", path},
	}
	for _, r := range rows {
		for _, ln := range fieldLines(innerW, r[0], r[1]) {
			if len(body) >= height-2 {
				return body
			}
			// Style the label prefix muted, value plain.
			if len(ln) >= 10 {
				body = append(body, t.muted.paint(ln[:10])+ln[10:])
			} else {
				body = append(body, ln)
			}
		}
	}
	return body
}

func (m *tuiModel) sourceListLayout(width, height int) (start, visible int) {
	st := m.st()
	innerH := height - 2
	// Keep the last body row for the clickable Add source button.
	visible = innerH - 1
	if visible < 0 {
		visible = 0
	}
	if len(st.Sources) == 0 {
		return 0, visible
	}
	start = tuiWindow(m.sourceCursor, len(st.Sources), visible)
	return start, visible
}

func (m *tuiModel) sourcesListBody(width, height int) []string {
	t := m.theme
	_, _, _, _, _, _, _, _, _, _, _, pointer := t.glyphs()
	innerW, innerH := width-4, height-2
	st := m.st()
	if innerH < 1 {
		return nil
	}
	start, visible := m.sourceListLayout(width, height)
	var lines []string
	if len(st.Sources) == 0 {
		lines = append(lines, t.muted.paint("no sources configured"))
	} else {
		for r := 0; r < visible && start+r < len(st.Sources); r++ {
			idx := start + r
			s := st.Sources[idx]
			ptr := " "
			if idx == m.sourceCursor {
				ptr = pointer
			}
			line := ptr + " " + s.Name + "  " + s.Range + " -> " + s.Resolved + " (" + s.SHA + ")"
			if s.DevBranch != "" {
				line += "  DEV " + s.DevBranch
			}
			if s.ImportOnly {
				line += "  import-only"
			}
			if idx == m.sourceCursor {
				lines = append(lines, t.selected.paint(tuiPad(tuiPlainClip(line, innerW), innerW)))
			} else {
				lb := newTUILine(innerW)
				lb.addStyled(t.accent, ptr).addPlain(" ")
				lb.addStyled(t.bold, s.Name)
				lb.addStyled(t.muted, "  "+s.Range+" -> ")
				lb.addPlain(s.Resolved + " (" + s.SHA + ")")
				if s.DevBranch != "" {
					lb.addStyled(t.warn, "  DEV "+s.DevBranch)
				}
				if s.ImportOnly {
					lb.addStyled(t.muted, "  import-only")
				}
				lines = append(lines, lb.String())
			}
		}
	}
	rowLimit := innerH - 1
	if rowLimit < 0 {
		rowLimit = 0
	}
	if len(lines) > rowLimit {
		lines = lines[:rowLimit]
	}
	for len(lines) < rowLimit {
		lines = append(lines, "")
	}
	add := newTUILine(innerW)
	add.addStyled(t.key, "[ + ]").addPlain(" ").addStyled(t.accent, "Add source repository")
	lines = append(lines, add.String())
	return lines
}

func (m *tuiModel) sourceDetailBody(width, height int) []string {
	t := m.theme
	innerW := width - 4
	st := m.st()
	if len(st.Sources) == 0 {
		return []string{t.muted.paint("no source selected")}
	}
	m.clampCursors()
	s := st.Sources[m.sourceCursor]
	dev := "—"
	if s.DevBranch != "" {
		dev = s.DevBranch
	}
	mode := "editable"
	if s.ImportOnly {
		mode = "import-only"
	}
	rows := [][2]string{
		{"name:", s.Name},
		{"git:", s.Git},
		{"ref:", s.Range},
		{"resolved:", s.Resolved},
		{"commit:", s.SHA},
		{"dev:", dev},
		{"mode:", mode},
	}
	if s.ContentGit != "" {
		rows = append(rows, [2]string{"content:", s.ContentGit + " -> " + s.ContentResolved + " (" + s.ContentSHA + ")"})
	}
	var body []string
	for _, r := range rows {
		for _, ln := range fieldLines(innerW, r[0], r[1]) {
			if len(body) >= height-2 {
				return body
			}
			if len(ln) >= 10 {
				body = append(body, t.muted.paint(ln[:10])+ln[10:])
			} else {
				body = append(body, ln)
			}
		}
	}
	return body
}

func (m *tuiModel) governanceBody(width, height int) []string {
	t := m.theme
	innerW := width - 4
	st := m.st()
	var body []string
	add := func(label, value string) {
		for _, ln := range fieldLines(innerW, label, value) {
			if len(body) >= height-2 {
				return
			}
			if len(ln) >= 10 {
				body = append(body, t.muted.paint(ln[:10])+ln[10:])
			} else {
				body = append(body, ln)
			}
		}
	}
	provider := "—"
	if st.ProviderName != "" {
		provider = st.ProviderName
	}
	add("provider:", provider)
	if st.ProviderName != "" {
		add("catalog:", fmt.Sprintf("%d models · default %s", st.ProviderModel, st.ProviderDef))
	}
	policy := "—"
	if st.PolicyActive {
		mode := "soft"
		if st.PolicyStrict {
			mode = "strict"
		}
		policy = fmt.Sprintf("%s (%d allowed)", mode, st.PolicyAllowed)
	}
	add("policy:", policy)
	if st.PolicySub != "" {
		add("subagent:", st.PolicySub)
	}
	add("doctor:", fmt.Sprintf("%d problem(s)", st.DoctorCount))
	if len(st.Dev) > 0 {
		var parts []string
		for name, branch := range st.Dev {
			parts = append(parts, name+"="+branch)
		}
		add("dev:", strings.Join(parts, ", "))
	}
	if len(st.Warnings) == 0 {
		add("warnings:", "none")
	} else {
		add("warnings:", fmt.Sprintf("%d", len(st.Warnings)))
		for _, w := range st.Warnings {
			for _, ln := range tuiWrapText("- "+w, innerW) {
				if len(body) >= height-2 {
					return body
				}
				body = append(body, t.warn.paint(ln))
			}
		}
	}
	return body
}

func (m *tuiModel) renderSources(f *tuiFrame, y, bodyH int) {
	t := m.theme
	w := f.width
	st := m.st()
	if w >= 88 && bodyH >= 10 {
		leftW := w * 38 / 100
		if leftW < 32 {
			leftW = 32
		}
		if leftW > 52 {
			leftW = 52
		}
		rightW := w - leftW
		topH := bodyH / 2
		if topH < 5 {
			topH = 5
		}
		botH := bodyH - topH
		left := t.panel(leftW, bodyH, fmt.Sprintf("Sources (%d)", len(st.Sources)), m.sourcesListBody(leftW, bodyH), true)
		detail := t.panel(rightW, topH, "Source detail", m.sourceDetailBody(rightW, topH), false)
		gov := t.panel(rightW, botH, "Governance", m.governanceBody(rightW, botH), false)
		for i := 0; i < bodyH; i++ {
			right := ""
			if i < topH {
				right = detail[i]
			} else {
				right = gov[i-topH]
			}
			f.setRow(y+i, left[i]+right)
		}
		m.sourceListRegions(f, 0, y, leftW, bodyH)
		f.addRegion(leftW, y, w-1, y+bodyH-1, "panel:detail")
		return
	}
	srcH := len(st.Sources) + 2
	if srcH < 4 {
		srcH = 4
	}
	if srcH > bodyH/2 {
		srcH = bodyH / 2
	}
	if srcH < 3 {
		srcH = 3
	}
	detailH := bodyH - srcH
	govH := 0
	if detailH > 8 {
		govH = detailH / 2
		if govH < 4 {
			govH = 4
		}
		detailH = detailH - govH
	}
	if detailH < 3 {
		detailH = 3
		govH = bodyH - srcH - detailH
	}
	srcPanel := t.panel(w, srcH, fmt.Sprintf("Sources (%d)", len(st.Sources)), m.sourcesListBody(w, srcH), true)
	detailPanel := t.panel(w, detailH, "Source detail", m.sourceDetailBody(w, detailH), false)
	for i := 0; i < srcH; i++ {
		f.setRow(y+i, srcPanel[i])
	}
	for i := 0; i < detailH; i++ {
		f.setRow(y+srcH+i, detailPanel[i])
	}
	m.sourceListRegions(f, 0, y, w, srcH)
	if govH >= 3 {
		govPanel := t.panel(w, govH, "Governance", m.governanceBody(w, govH), false)
		for i := 0; i < govH; i++ {
			f.setRow(y+srcH+detailH+i, govPanel[i])
		}
	}
}

func (m *tuiModel) sourceListRegions(f *tuiFrame, x, y, width, height int) {
	f.addRegion(x, y, x+width-1, y+height-1, "panel:sources")
	start, visible := m.sourceListLayout(width, height)
	st := m.st()
	for r := 0; r < visible && start+r < len(st.Sources); r++ {
		rowY := y + 1 + r
		f.addRegion(x+1, rowY, x+width-2, rowY, fmt.Sprintf("source:%d", start+r))
	}
	if height >= 3 {
		addY := y + height - 2
		f.addRegion(x+1, addY, x+width-2, addY, "addsource")
	}
}

func (m *tuiModel) renderActivity(f *tuiFrame, y, bodyH int) {
	t := m.theme
	w := f.width
	innerW, innerH := w-4, bodyH-2
	all := m.activityStyled(innerW)
	if len(all) == 0 {
		all = []string{t.muted.paint("no activity yet")}
	}
	lines := m.sliceActivity(all, innerH)
	panel := t.panel(w, bodyH, "Activity", lines, true)
	for i := 0; i < bodyH; i++ {
		f.setRow(y+i, panel[i])
	}
	f.addRegion(0, y, w-1, y+bodyH-1, "panel:activity")
}

func tuiHelpLines() []string {
	return []string{
		"Navigation",
		"  ←/→ · h/l · Tab  switch view; ↑/↓ move/scroll",
		"  Enter/Space  activate action / toggle component",
		"  PgUp/PgDn · Home/End  page / jump; / filter",
		"  ? help  ·  q / Ctrl+C quit",
		"",
		"Actions",
		"  s setup · u update · v verify · d doctor",
		"  r refresh · S selfupdate",
		"  a apply pending (Components) / add source (Sources)",
		"  w / Enter why (selected component)",
		"  y run · n/Esc cancel confirmation dialogs",
		"",
		"Mouse",
		"  click tabs, rows, actions, buttons; wheel scrolls",
		"",
		"Status",
		"  lock current = lock bytes match last applied stamp",
		"  STALE = lock moved since apply; update refreshes pins",
	}
}

func tuiTailClip(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if tuiVisibleWidth(s) <= width {
		return s
	}
	runes := []rune(s)
	w := 0
	i := len(runes)
	for i > 0 {
		rw := tuiRuneWidth(runes[i-1])
		if w+rw > width {
			break
		}
		w += rw
		i--
	}
	return string(runes[i:])
}

func (m *tuiModel) sourceFormBody(innerW int) []string {
	t := m.theme
	f := m.modal.form
	if f == nil {
		f = newTUIAddSourceForm()
	}
	var body []string
	body = append(body, t.muted.paint("Enter a git repository URL; Tab/↑↓ moves fields."))
	body = append(body, "")
	labels := []string{"git url:", "ref:", "name:", "manifest:"}
	for i, label := range labels {
		lb := newTUILine(innerW)
		lb.addStyled(t.muted, tuiPad(label, 10))
		val := *f.field(i)
		fieldW := innerW - 12
		if fieldW < 1 {
			fieldW = 1
		}
		if i == f.focus {
			disp := tuiTailClip(val, fieldW-1)
			lb.addStyled(t.accent, "[")
			lb.addStyled(t.bold, disp)
			lb.addStyled(t.accent, "█")
			lb.addStyled(t.accent, "]")
		} else {
			lb.addStyled(t.border, "[")
			lb.addPlain(tuiTailClip(val, fieldW))
			lb.addStyled(t.border, "]")
		}
		body = append(body, lb.String())
	}
	if f.err != "" {
		body = append(body, t.err.paint(f.err))
	}
	body = append(body, "")
	body = append(body, t.muted.paint("Tab/↑↓ field · Enter add · Esc cancel"))
	return body
}

func (m *tuiModel) renderModal(f *tuiFrame) {
	if m.modal == nil {
		return
	}
	t := m.theme
	w, h := f.width, f.height
	modalW := w - 4
	if modalW > 68 {
		modalW = 68
	}
	if modalW < 20 {
		modalW = w
	}
	innerW := modalW - 4
	if innerW < 1 {
		innerW = 1
	}
	var body []string
	buttonsLine := -1
	btnNOffset := 0
	isForm := m.modal.kind == tuiModalAddSource
	switch m.modal.kind {
	case tuiModalHelp:
		for _, raw := range tuiHelpLines() {
			heading := raw == "Navigation" || raw == "Actions" || raw == "Mouse" || raw == "Status"
			for _, wrapped := range tuiWrapText(raw, innerW) {
				if heading {
					body = append(body, t.title.paint(wrapped))
				} else {
					body = append(body, wrapped)
				}
			}
		}
	case tuiModalAddSource:
		body = m.sourceFormBody(innerW)
	default:
		for _, raw := range m.modal.lines {
			for _, wrapped := range tuiWrapText(raw, innerW) {
				body = append(body, wrapped)
			}
		}
		body = append(body, "")
		bl := newTUILine(innerW)
		bl.addStyled(t.key, "[ y ]").addPlain(" Run    ").addStyled(t.key, "[ n ]").addPlain(" Cancel")
		btnPlain := "[ y ] Run    [ n ] Cancel"
		btnNOffset = strings.Index(btnPlain, "[ n ]")
		buttonsLine = len(body)
		body = append(body, bl.String())
	}
	modalH := len(body) + 2
	if modalH > h-2 {
		modalH = h - 2
		if modalH < 3 {
			modalH = 3
		}
		body = body[:modalH-2]
		if buttonsLine >= len(body) {
			buttonsLine = -1
		}
	}
	title := m.modal.title
	panel := t.panel(modalW, modalH, title, body, true)
	x := (w - modalW) / 2
	y := (h - modalH) / 2
	if y < 0 {
		y = 0
	}
	for i := 0; i < modalH; i++ {
		line := newTUILine(w)
		line.spaces(x)
		line.addPlain(panel[i])
		line.fill()
		f.setRow(y+i, line.String())
	}
	if m.modal.kind == tuiModalHelp {
		f.addRegion(x, y, x+modalW-1, y+modalH-1, "modal:close")
		return
	}
	if isForm {
		return
	}
	if buttonsLine >= 0 && buttonsLine < len(body) {
		rowY := y + 1 + buttonsLine
		xInner := x + 2
		if btnNOffset < 0 {
			btnNOffset = 0
		}
		f.addRegion(xInner, rowY, xInner+4, rowY, "modal:yes")
		f.addRegion(xInner+btnNOffset, rowY, xInner+btnNOffset+4, rowY, "modal:no")
	}
}
