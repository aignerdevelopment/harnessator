// Copyright 2026 Roland Aigner (https://www.aignerdevelopment.com)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func tuiTestKey(k string) tuiEvent {
	text := ""
	if len(k) == 1 && k >= " " && k <= "~" {
		text = k
	}
	return tuiEvent{kind: tuiKeyEvent, key: k, text: text}
}

func tuiTestModel(t *testing.T) (*tuiModel, string) {
	t.Helper()
	t.Setenv("HARNESSATOR_HOME", t.TempDir())
	proj := t.TempDir()
	var out, errOut strings.Builder
	url := mkSourceRepo(t)
	if code := Run(&out, &errOut, []string{"init", "--targets", "opencode,claude", "--source", url, "--ref", "~v0.1", proj}); code != 0 {
		t.Fatalf("init: %s%s", out.String(), errOut.String())
	}
	cfg := filepath.Join(proj, "harnessator.toml")
	if code := Run(&out, &errOut, []string{"enable", "--config", cfg, "agentictools-src:minimal"}); code != 0 {
		t.Fatalf("enable: %s%s", out.String(), errOut.String())
	}
	if code := Run(&out, &errOut, []string{"setup", "--config", cfg}); code != 0 {
		t.Fatalf("setup: %s%s", out.String(), errOut.String())
	}
	m := newTUIModel(cfg)
	m.theme = tuiNewThemeMode(0, true)
	m.width, m.height = 100, 30
	if m.state == nil || m.state.Err != "" {
		t.Fatalf("state load failed: %+v", m.state)
	}
	return m, cfg
}

func tuiAssertsFrame(t *testing.T, f *tuiFrame, w, h int) string {
	t.Helper()
	if len(f.lines) != h {
		t.Fatalf("frame height %d, want %d", len(f.lines), h)
	}
	var plain []string
	for i, line := range f.lines {
		if got := tuiVisibleWidth(line); got != w {
			t.Fatalf("row %d visible width %d, want %d: %q", i, got, w, tuiStripANSI(line))
		}
		plain = append(plain, tuiStripANSI(line))
	}
	return strings.Join(plain, "\n")
}

func TestTUIFullScreenDashboard(t *testing.T) {
	m, _ := tuiTestModel(t)
	m.width, m.height = 100, 30
	text := tuiAssertsFrame(t, m.renderFrame(), 100, 30)
	for _, want := range []string{
		"harnessator", "Plan", "Targets", "Actions", "Activity",
		"Setup", "Selfupdate", "lock current", "Dashboard", "Components", "Sources",
		"rule", "opencode", "claude",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("dashboard missing %q:\n%s", want, text)
		}
	}
	// The same model renders cleanly at the cramped minimum size.
	m.width, m.height = 80, 24
	text = tuiAssertsFrame(t, m.renderFrame(), 80, 24)
	if !strings.Contains(text, "Plan") || !strings.Contains(text, "Actions") {
		t.Errorf("80x24 dashboard missing panels:\n%s", text)
	}
	m.width, m.height = 40, 10
	text = tuiAssertsFrame(t, m.renderFrame(), 40, 10)
	if !strings.Contains(text, "terminal too small") {
		t.Errorf("compact frame missing message:\n%s", text)
	}
}

func TestTUIKeyboardNavigationAndFilter(t *testing.T) {
	m, _ := tuiTestModel(t)
	m.width, m.height = 100, 30
	m.renderFrame()
	// Cursor arrows switch tabs (right), then vertical list navigation.
	m.handleEvent(tuiTestKey("right"))
	if m.view != tuiViewComponents {
		t.Fatalf("right arrow did not switch to components: %v", m.view)
	}
	items := m.filteredItems()
	if len(items) < 2 {
		t.Fatalf("expected several components, got %d", len(items))
	}
	m.handleEvent(tuiTestKey("down"))
	if m.itemCursor != 1 {
		t.Fatalf("down arrow cursor=%d, want 1", m.itemCursor)
	}
	m.handleEvent(tuiTestKey("left"))
	if m.view != tuiViewDashboard {
		t.Fatalf("left arrow did not return to dashboard")
	}
	// `/` opens the filter; typed runes narrow the list; Enter commits.
	m.handleEvent(tuiTestKey("/"))
	if m.view != tuiViewComponents || !m.filterMode {
		t.Fatalf("filter not active: view=%v filterMode=%v", m.view, m.filterMode)
	}
	for _, ch := range "00-agent" {
		m.handleEvent(tuiTestKey(string(ch)))
	}
	filtered := m.filteredItems()
	if len(filtered) == 0 {
		t.Fatalf("filter %q found no items", m.filter)
	}
	allMatch := true
	for _, it := range filtered {
		if !strings.Contains(strings.ToLower(it.Ref), "00-agent") {
			allMatch = false
		}
	}
	if !allMatch {
		t.Fatalf("filter returned non-matching items: %+v", filtered)
	}
	m.handleEvent(tuiTestKey("enter"))
	if m.filterMode {
		t.Fatalf("enter did not close filter mode")
	}
	m.renderFrame()
}

func TestTUIMouseClicksAndWheel(t *testing.T) {
	m, _ := tuiTestModel(t)
	m.width, m.height = 100, 30
	m.renderFrame()
	// Find the clickable Components tab region by hit-testing the tab row.
	clickX, clickY := -1, -1
	for x := 0; x < m.width; x++ {
		if act, ok := m.regionsActionAt(x, 2); ok && act == "tab:1" {
			clickX, clickY = x, 2
			break
		}
	}
	if clickX < 0 {
		t.Fatalf("no clickable Components tab region")
	}
	m.handleEvent(tuiEvent{kind: tuiMouseEvent, mouse: tuiMouse{x: clickX, y: clickY, button: "left"}})
	if m.view != tuiViewComponents {
		t.Fatalf("mouse click on tab did not switch view")
	}
	m.renderFrame()
	// Click the second visible component row.
	rowX, rowY, rowIdx := -1, -1, -1
	for _, r := range m.regions {
		if strings.HasPrefix(r.action, "item:") {
			var idx int
			for _, c := range r.action[len("item:"):] {
				idx = idx*10 + int(c-'0')
			}
			if idx == 1 {
				rowX, rowY, rowIdx = r.x1, r.y1, idx
				break
			}
		}
	}
	if rowIdx < 0 {
		t.Fatalf("no clickable item row for second component")
	}
	m.handleEvent(tuiEvent{kind: tuiMouseEvent, mouse: tuiMouse{x: rowX, y: rowY, button: "left"}})
	if m.itemCursor != 1 {
		t.Fatalf("click on row selected %d, want 1", m.itemCursor)
	}
	// Wheel over the list moves the selection (up then back down).
	m.handleEvent(tuiEvent{kind: tuiMouseEvent, mouse: tuiMouse{x: rowX, y: rowY, button: "wheelup"}})
	if m.itemCursor != 0 {
		t.Fatalf("wheelup cursor=%d, want 0", m.itemCursor)
	}
	m.handleEvent(tuiEvent{kind: tuiMouseEvent, mouse: tuiMouse{x: rowX, y: rowY, button: "wheeldown"}})
	if m.itemCursor != 1 {
		t.Fatalf("wheeldown cursor=%d, want 1", m.itemCursor)
	}
	// Dashboard action click opens the confirmation modal.
	m.switchView(tuiViewDashboard)
	m.renderFrame()
	ax, ay := -1, -1
	for _, r := range m.regions {
		if r.action == "action:v" {
			ax, ay = r.x1, r.y1
			break
		}
	}
	if ax < 0 {
		t.Fatalf("no clickable verify action region")
	}
	m.handleEvent(tuiEvent{kind: tuiMouseEvent, mouse: tuiMouse{x: ax, y: ay, button: "left"}})
	if !m.busy || m.actionLabel != "verify" {
		t.Fatalf("clicking verify did not launch job: busy=%v label=%q", m.busy, m.actionLabel)
	}
}

// regionsActionAt is a test helper mirroring the frame hit test on the
// model's last rendered regions.
func (m *tuiModel) regionsActionAt(x, y int) (string, bool) {
	for i := len(m.regions) - 1; i >= 0; i-- {
		r := m.regions[i]
		if x >= r.x1 && x <= r.x2 && y >= r.y1 && y <= r.y2 {
			return r.action, true
		}
	}
	return "", false
}

func TestTUIModalConfirmAndActionFinish(t *testing.T) {
	m, _ := tuiTestModel(t)
	m.width, m.height = 100, 30
	m.renderFrame()
	// `s` opens a confirmation showing the exact CLI command.
	if job := m.handleEvent(tuiTestKey("s")); job != nil {
		t.Fatalf("setup should wait for confirmation")
	}
	if m.modal == nil || m.modal.kind != tuiModalConfirm {
		t.Fatalf("expected confirm modal")
	}
	text := tuiAssertsFrame(t, m.renderFrame(), 100, 30)
	if !strings.Contains(text, "harnessator setup") {
		t.Errorf("confirm modal missing command:\n%s", text)
	}
	// `n` cancels; `s` then `y` launches the job.
	m.handleEvent(tuiTestKey("n"))
	if m.modal != nil || m.busy {
		t.Fatalf("n did not cancel modal")
	}
	m.handleEvent(tuiTestKey("s"))
	job := m.handleEvent(tuiTestKey("y"))
	if job == nil || !m.busy || job.cmd != "harnessator setup" {
		t.Fatalf("y did not launch setup: job=%+v busy=%v", job, m.busy)
	}
	// Run it for real and pump the result through the model.
	out, err := job.fn(context.Background())
	if err != nil {
		t.Fatalf("setup job failed: %v\n%s", err, out)
	}
	st := tuiLoadState(context.Background(), m.cfg)
	m.finishAction(tuiActionResult{label: job.label, cmd: job.cmd, output: out, err: err, state: st})
	if m.busy {
		t.Fatalf("model still busy after result")
	}
	joined := strings.Join(m.activity, "\n")
	if !strings.Contains(joined, "$ harnessator setup") || !strings.Contains(joined, "✓ setup ok") {
		t.Errorf("activity missing command/result:\n%s", joined)
	}
	// Help overlay opens on ? and closes on any click inside it.
	m.handleEvent(tuiTestKey("?"))
	if m.modal == nil || m.modal.kind != tuiModalHelp {
		t.Fatalf("? did not open help modal")
	}
	m.renderFrame()
	var hx, hy int = -1, -1
	for _, r := range m.regions {
		if r.action == "modal:close" {
			hx, hy = r.x1+1, r.y1+1
			break
		}
	}
	if hx < 0 {
		t.Fatalf("help modal has no close region")
	}
	m.handleEvent(tuiEvent{kind: tuiMouseEvent, mouse: tuiMouse{x: hx, y: hy, button: "left"}})
	if m.modal != nil {
		t.Fatalf("click inside help did not close it")
	}
}

func TestTUIComponentToggleApplyOnLeave(t *testing.T) {
	m, _ := tuiTestModel(t)
	m.width, m.height = 100, 30
	m.renderFrame()
	m.handleEvent(tuiTestKey("right")) // Components
	if m.view != tuiViewComponents {
		t.Fatalf("expected components view")
	}
	for i, it := range m.filteredItems() {
		if !it.Skipped && !strings.Contains(it.Reason, "always") {
			m.itemCursor = i
		}
	}
	first, ok := m.selectedItem()
	if !ok {
		t.Fatalf("no component selected")
	}
	if first.Skipped || strings.Contains(first.Reason, "always") {
		t.Fatalf("fixture expected toggleable enabled item: %+v", first)
	}
	// Space toggles into a pending state; a second space reverts it.
	m.handleEvent(tuiTestKey("space"))
	if len(m.pending) != 1 || m.pending[first.Ref] {
		t.Fatalf("space did not stage disable: %+v", m.pending)
	}
	text := tuiAssertsFrame(t, m.renderFrame(), 100, 30)
	if !strings.Contains(text, "pending") || !strings.Contains(text, "pending disable") {
		t.Errorf("pending state not rendered:\n%s", text)
	}
	m.handleEvent(tuiTestKey("space"))
	if len(m.pending) != 0 {
		t.Fatalf("second space did not clear pending: %+v", m.pending)
	}
	// Stage again, then try to leave: confirmation blocks the switch.
	m.handleEvent(tuiTestKey("space"))
	m.handleEvent(tuiTestKey("right"))
	if m.view != tuiViewComponents {
		t.Fatalf("left components without applying/confirming")
	}
	if m.modal == nil || m.modal.kind != tuiModalConfirm || m.modal.afterView == nil {
		t.Fatalf("leaving with pending did not open apply confirm: %+v", m.modal)
	}
	if !strings.Contains(strings.Join(m.modal.lines, "\n"), "disable") {
		t.Errorf("apply modal missing change list: %v", m.modal.lines)
	}
	// Cancel stays put with pending changes intact.
	m.handleEvent(tuiTestKey("n"))
	if m.modal != nil || m.view != tuiViewComponents || len(m.pending) != 1 {
		t.Fatalf("cancel changed state: modal=%v view=%v pending=%v", m.modal, m.view, m.pending)
	}
	// Confirm launches the staged command job and switches to the target view.
	m.handleEvent(tuiTestKey("right"))
	job := m.handleEvent(tuiTestKey("y"))
	if job == nil || job.label != "apply" || len(job.cmds) != 1 || !strings.Contains(job.cmds[0], "harnessator disable") {
		t.Fatalf("apply job wrong: %+v", job)
	}
	if !m.busy || len(m.pending) != 0 || m.view != tuiViewSources {
		t.Fatalf("apply launch state: busy=%v pending=%v view=%v", m.busy, m.pending, m.view)
	}
	joined := strings.Join(m.activity, "\n")
	if !strings.Contains(joined, "$ harnessator disable "+first.Ref) {
		t.Errorf("activity missing apply command:\n%s", joined)
	}
	// Execute and pump result to clear busy.
	out, err := job.fn(context.Background())
	if err != nil {
		t.Fatalf("apply job failed: %v\n%s", err, out)
	}
	st := tuiLoadState(context.Background(), m.cfg)
	m.finishAction(tuiActionResult{label: job.label, cmds: job.cmds, output: out, err: err, state: st})
	if m.busy || !strings.Contains(strings.Join(m.activity, "\n"), "✓ apply ok") {
		t.Errorf("apply result not recorded: busy=%v\n%s", m.busy, strings.Join(m.activity, "\n"))
	}
	// Quit with pending changes asks before quitting.
	m.view = tuiViewComponents
	m.pending = map[string]bool{first.Ref: false}
	m.handleEvent(tuiTestKey("q"))
	if m.quit || m.modal == nil || !m.modal.quitAfter {
		t.Fatalf("q with pending did not open quit confirm: quit=%v modal=%+v", m.quit, m.modal)
	}
	m.handleEvent(tuiTestKey("n"))
}

func TestTUISourcesAddButtonAndForm(t *testing.T) {
	m, _ := tuiTestModel(t)
	m.width, m.height = 100, 30
	m.view = tuiViewSources
	m.renderFrame()
	ax, ay := -1, -1
	for _, r := range m.regions {
		if r.action == "addsource" {
			ax, ay = r.x1, r.y1
			break
		}
	}
	if ax < 0 {
		t.Fatalf("no clickable Add source button in Sources view")
	}
	text := tuiAssertsFrame(t, m.renderFrame(), 100, 30)
	if !strings.Contains(text, "Add source repository") {
		t.Errorf("Add source button label missing:\n%s", text)
	}
	m.handleEvent(tuiEvent{kind: tuiMouseEvent, mouse: tuiMouse{x: ax, y: ay, button: "left"}})
	if m.modal == nil || m.modal.kind != tuiModalAddSource || m.modal.form == nil {
		t.Fatalf("clicking Add source did not open form: %+v", m.modal)
	}
	// Enter on empty URL keeps the form open with an error.
	m.handleEvent(tuiTestKey("enter"))
	if m.modal == nil || m.modal.kind != tuiModalAddSource || m.modal.form.err == "" {
		t.Fatalf("empty URL should show form error: %+v", m.modal)
	}
	// Type a URL, tab to ref, clear it, then submit -> confirm modal.
	for _, ch := range "file:///tmp/new-source.git" {
		m.handleEvent(tuiEvent{kind: tuiKeyEvent, key: string(ch), text: string(ch)})
	}
	m.handleEvent(tuiTestKey("tab"))
	for i := 0; i < 4; i++ {
		m.handleEvent(tuiTestKey("backspace"))
	}
	m.handleEvent(tuiTestKey("tab")) // name
	m.handleEvent(tuiTestKey("tab")) // manifest
	m.handleEvent(tuiTestKey("enter"))
	if m.modal == nil || m.modal.kind != tuiModalConfirm || m.modal.job == nil {
		t.Fatalf("submitting source form did not reach confirm: %+v", m.modal)
	}
	if !strings.Contains(m.modal.job.cmd, "harnessator source add file:///tmp/new-source.git") {
		t.Errorf("source add command = %q", m.modal.job.cmd)
	}
	// Cancel closes the flow.
	m.handleEvent(tuiTestKey("n"))
	if m.modal != nil {
		t.Fatalf("cancel did not close source add modal")
	}
	// `a` in Sources reopens the form; Esc cancels it.
	m.handleEvent(tuiTestKey("a"))
	if m.modal == nil || m.modal.kind != tuiModalAddSource {
		t.Fatalf("a in Sources did not open add form")
	}
	m.handleEvent(tuiTestKey("esc"))
	if m.modal != nil {
		t.Fatalf("esc did not close add form")
	}
}

func TestTUISelfupdateAndHelp(t *testing.T) {
	m, _ := tuiTestModel(t)
	m.width, m.height = 100, 30
	m.renderFrame()
	m.handleEvent(tuiTestKey("S"))
	if m.modal == nil || m.modal.kind != tuiModalConfirm || m.modal.job == nil ||
		m.modal.job.cmd != "harnessator selfupdate" {
		t.Fatalf("S did not open selfupdate confirm: %+v", m.modal)
	}
	m.handleEvent(tuiTestKey("n"))
	m.handleEvent(tuiTestKey("?"))
	text := tuiAssertsFrame(t, m.renderFrame(), 100, 30)
	for _, want := range []string{"lock current", "last applied stamp", "S selfupdate", "add source", "toggle component"} {
		if !strings.Contains(text, want) {
			t.Errorf("help missing %q:\n%s", want, text)
		}
	}
}

func TestTUIInputParser(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want []string
	}{
		{"arrows", "\x1b[A\x1b[B\x1b[C\x1b[D", []string{"up", "down", "right", "left"}},
		{"ss3", "\x1bOA\x1bOD", []string{"up", "left"}},
		{"paging", "\x1b[5~\x1b[6~\x1b[H\x1b[F", []string{"pgup", "pgdown", "home", "end"}},
		{"keys", "\r\t\x7f ", []string{"enter", "tab", "backspace", "space"}},
		{"utf8", "é", []string{"é"}},
	}
	for _, tc := range cases {
		events, rest, incomplete := tuiParseEvents([]byte(tc.in))
		if incomplete || len(rest) != 0 {
			t.Errorf("%s: incomplete=%v rest=%q", tc.name, incomplete, rest)
		}
		var got []string
		for _, ev := range events {
			got = append(got, ev.key)
		}
		if strings.Join(got, ",") != strings.Join(tc.want, ",") {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
	events, _, incomplete := tuiParseEvents([]byte("\x1b[<0;12;5M"))
	if incomplete || len(events) != 1 || events[0].kind != tuiMouseEvent ||
		events[0].mouse.button != "left" || events[0].mouse.x != 11 || events[0].mouse.y != 4 {
		t.Errorf("SGR click parse: %+v incomplete=%v", events, incomplete)
	}
	events, _, _ = tuiParseEvents([]byte("\x1b[<65;3;4M"))
	if len(events) != 1 || events[0].mouse.button != "wheeldown" || events[0].mouse.x != 2 || events[0].mouse.y != 3 {
		t.Errorf("SGR wheel parse: %+v", events)
	}
	events, rest, incomplete := tuiParseEvents([]byte("\x1b["))
	if !incomplete || string(rest) != "\x1b[" || len(events) != 0 {
		t.Errorf("split CSI should stay pending: events=%+v rest=%q incomplete=%v", events, rest, incomplete)
	}
}
