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
	"bytes"
	"context"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

type tuiView int

const (
	tuiViewDashboard tuiView = iota
	tuiViewComponents
	tuiViewSources
	tuiViewActivity
	tuiViewCount
)

type tuiAction struct {
	key   string
	label string
	hint  string
}

var tuiActions = []tuiAction{
	{"s", "Setup", "current"},
	{"u", "Update", "review"},
	{"v", "Verify", "check"},
	{"d", "Doctor", "all good"},
	{"r", "Refresh", "reload"},
	{"S", "Selfupdate", "new binary"},
}

type tuiModalKind int

const (
	tuiModalHelp tuiModalKind = iota
	tuiModalConfirm
	tuiModalAddSource
)

type tuiModal struct {
	kind      tuiModalKind
	title     string
	lines     []string
	job       *tuiJob
	afterView *tuiView
	quitAfter bool
	form      *tuiAddSourceForm
}

type tuiJob struct {
	label string
	cmd   string
	cmds  []string
	fn    func(context.Context) (string, error)
}

func (j *tuiJob) commandList() []string {
	if len(j.cmds) > 0 {
		return j.cmds
	}
	if j.cmd != "" {
		return []string{j.cmd}
	}
	return nil
}

type tuiActionResult struct {
	label  string
	cmd    string
	cmds   []string
	output string
	err    error
	state  *tuiState
}

type tuiAddSourceForm struct {
	url, ref, name, manifest string
	focus                    int
	err                      string
}

func newTUIAddSourceForm() *tuiAddSourceForm {
	return &tuiAddSourceForm{ref: "main"}
}

func (f *tuiAddSourceForm) field(i int) *string {
	switch i {
	case 0:
		return &f.url
	case 1:
		return &f.ref
	case 2:
		return &f.name
	default:
		return &f.manifest
	}
}

func (f *tuiAddSourceForm) current() *string { return f.field(f.focus) }

const (
	tuiNoticeInfo = iota
	tuiNoticeOK
	tuiNoticeWarn
	tuiNoticeErr
)

type tuiModel struct {
	cfg   string
	state *tuiState
	theme *tuiTheme

	width, height int
	view          tuiView

	actionCursor int
	itemCursor   int
	sourceCursor int
	filter       string
	filterMode   bool
	filterPrev   string

	activity       []string
	activityScroll int

	pending         map[string]bool // ref -> desired active state (true=enabled)
	busy            bool
	spin            int
	actionLabel     string
	modal           *tuiModal
	notice          string
	noticeKind      int
	regions         []tuiRegion
	quit            bool
	quitAfterAction bool
	loadState       func(context.Context, string) *tuiState
}

func newTUIModel(cfg string) *tuiModel {
	m := &tuiModel{
		cfg:       cfg,
		theme:     tuiNewTheme(),
		width:     80,
		height:    24,
		view:      tuiViewDashboard,
		pending:   map[string]bool{},
		loadState: tuiLoadState,
	}
	m.state = m.loadState(context.Background(), cfg)
	m.activity = append(m.activity, "harnessator tui · ready")
	if m.state != nil && m.state.Err != "" {
		m.notice = m.state.Err
		m.noticeKind = tuiNoticeErr
		m.activity = append(m.activity, "state error: "+m.state.Err)
	}
	return m
}

func (m *tuiModel) filteredItems() []tuiItem {
	if m.state == nil {
		return nil
	}
	if m.filter == "" {
		return m.state.Items
	}
	q := strings.ToLower(m.filter)
	out := make([]tuiItem, 0, len(m.state.Items))
	for _, it := range m.state.Items {
		blob := strings.ToLower(it.Ref + " " + it.Source + " " + it.Category + " " + it.ID + " " +
			it.Reason + " " + it.Desc + " " + it.SkipReason)
		if strings.Contains(blob, q) {
			out = append(out, it)
		}
	}
	return out
}

func (m *tuiModel) selectedItem() (tuiItem, bool) {
	items := m.filteredItems()
	if len(items) == 0 {
		m.itemCursor = 0
		return tuiItem{}, false
	}
	if m.itemCursor < 0 {
		m.itemCursor = 0
	}
	if m.itemCursor >= len(items) {
		m.itemCursor = len(items) - 1
	}
	return items[m.itemCursor], true
}

func (m *tuiModel) clampCursors() {
	items := m.filteredItems()
	if len(items) == 0 {
		m.itemCursor = 0
	} else if m.itemCursor >= len(items) {
		m.itemCursor = len(items) - 1
	}
	if m.itemCursor < 0 {
		m.itemCursor = 0
	}
	if m.actionCursor < 0 {
		m.actionCursor = len(tuiActions) - 1
	}
	if m.actionCursor >= len(tuiActions) {
		m.actionCursor = 0
	}
	srcs := 0
	if m.state != nil {
		srcs = len(m.state.Sources)
	}
	if srcs == 0 {
		m.sourceCursor = 0
	} else {
		if m.sourceCursor >= srcs {
			m.sourceCursor = srcs - 1
		}
		if m.sourceCursor < 0 {
			m.sourceCursor = 0
		}
	}
}

func (m *tuiModel) setState(st *tuiState) {
	ref := ""
	if it, ok := m.selectedItem(); ok {
		ref = it.Ref
	}
	m.state = st
	m.clampCursors()
	if ref != "" {
		for i, it := range m.filteredItems() {
			if it.Ref == ref {
				m.itemCursor = i
				break
			}
		}
	}
}

func tuiNormalizeView(v tuiView) tuiView {
	if v < 0 {
		return tuiViewCount - 1
	}
	if v >= tuiViewCount {
		return 0
	}
	return v
}

func (m *tuiModel) switchView(v tuiView) {
	m.view = tuiNormalizeView(v)
	m.notice = ""
}

func (m *tuiModel) requestSwitch(v tuiView) *tuiJob {
	v = tuiNormalizeView(v)
	if m.view == tuiViewComponents && v != tuiViewComponents && len(m.pending) > 0 && !m.busy {
		nv := v
		return m.openApplyModal("Apply changes before leaving?", &nv, false)
	}
	m.switchView(v)
	return nil
}

func (m *tuiModel) requestQuit() *tuiJob {
	if view := m.view; view == tuiViewComponents && len(m.pending) > 0 && !m.busy {
		return m.openApplyModal("Apply changes before quitting?", nil, true)
	}
	m.quit = true
	return nil
}

func (m *tuiModel) confirmModal() *tuiJob {
	if m.modal == nil {
		return nil
	}
	mv := m.modal
	m.modal = nil
	if mv.quitAfter {
		m.quitAfterAction = true
	}
	var job *tuiJob
	if mv.job != nil {
		job = m.launch(mv.job)
	}
	if mv.afterView != nil {
		m.switchView(*mv.afterView)
	}
	return job
}

func (m *tuiModel) logLine(s string) {
	for _, ln := range strings.Split(strings.TrimRight(s, "\n"), "\n") {
		m.activity = append(m.activity, ln)
	}
	if len(m.activity) > 600 {
		m.activity = append([]string{}, m.activity[len(m.activity)-600:]...)
	}
	m.activityScroll = 0
}

func (m *tuiModel) setNotice(kind int, text string) {
	m.noticeKind = kind
	m.notice = text
}

func (m *tuiModel) launch(job *tuiJob) *tuiJob {
	if job == nil {
		return nil
	}
	m.busy = true
	m.actionLabel = job.label
	for _, c := range job.commandList() {
		m.logLine("$ " + c)
	}
	if job.label == "apply" {
		m.pending = map[string]bool{}
	}
	m.notice = ""
	return job
}

func (m *tuiModel) finishAction(res tuiActionResult) {
	m.busy = false
	m.actionLabel = ""
	if strings.TrimSpace(res.output) != "" {
		m.logLine(res.output)
	}
	hasCmd := res.cmd != "" || len(res.cmds) > 0
	if res.err != nil {
		m.logLine("✗ " + res.label + ": " + res.err.Error())
		m.setNotice(tuiNoticeErr, res.label+" failed: "+res.err.Error())
	} else if hasCmd && res.label != "why" {
		m.logLine("✓ " + res.label + " ok")
		m.setNotice(tuiNoticeOK, res.label+" ok")
	}
	if res.state != nil {
		m.setState(res.state)
		if res.err == nil && res.state.Err != "" {
			m.setNotice(tuiNoticeWarn, "state: "+res.state.Err)
		}
	}
	if m.quitAfterAction {
		if res.err == nil {
			m.quit = true
		}
		m.quitAfterAction = false
	}
	m.clampCursors()
}

func (m *tuiModel) actionJob(action string) *tuiJob {
	switch action {
	case "setup", "update", "verify", "doctor":
		label := action
		cmd := "harnessator " + action
		cfg := m.cfg
		return &tuiJob{label: label, cmd: cmd, fn: func(ctx context.Context) (string, error) {
			return runAction(ctx, cfg, action)
		}}
	case "selfupdate":
		return &tuiJob{label: "selfupdate", cmd: "harnessator selfupdate", fn: func(ctx context.Context) (string, error) {
			_ = ctx
			return tuiCaptureBytes(func(stdout, stderr io.Writer) int {
				return selfupdateCmd(stdout, stderr, nil)
			})
		}}
	}
	return nil
}

func (m *tuiModel) whyJob() *tuiJob {
	it, ok := m.selectedItem()
	if !ok {
		m.setNotice(tuiNoticeWarn, "no component selected")
		return nil
	}
	ref := it.Ref
	cfg := m.cfg
	cmd := "harnessator why " + ref
	return &tuiJob{label: "why", cmd: cmd, fn: func(ctx context.Context) (string, error) {
		_ = ctx
		return tuiCaptureBytes(func(stdout, stderr io.Writer) int {
			return whyCmd(stdout, stderr, []string{"--config", cfg, ref})
		})
	}}
}

type tuiPendingChange struct {
	ref    string
	enable bool
}

func (m *tuiModel) pendingChanges() []tuiPendingChange {
	if len(m.pending) == 0 {
		return nil
	}
	var out []tuiPendingChange
	seen := map[string]bool{}
	if m.state != nil {
		for _, it := range m.state.Items {
			if enable, ok := m.pending[it.Ref]; ok && !seen[it.Ref] {
				out = append(out, tuiPendingChange{ref: it.Ref, enable: enable})
				seen[it.Ref] = true
			}
		}
	}
	var extra []string
	for ref := range m.pending {
		if !seen[ref] {
			extra = append(extra, ref)
		}
	}
	sort.Strings(extra)
	for _, ref := range extra {
		out = append(out, tuiPendingChange{ref: ref, enable: m.pending[ref]})
	}
	return out
}

func (m *tuiModel) itemPending(it tuiItem) (active bool, pending bool) {
	orig := !it.Skipped
	if v, ok := m.pending[it.Ref]; ok {
		return v, true
	}
	return orig, false
}

func (m *tuiModel) toggleSelected() {
	it, ok := m.selectedItem()
	if !ok {
		return
	}
	orig := !it.Skipped
	if cur, ok := m.pending[it.Ref]; ok {
		next := !cur
		if next == orig {
			delete(m.pending, it.Ref)
		} else {
			m.pending[it.Ref] = next
		}
	} else {
		m.pending[it.Ref] = !orig
	}
	n := len(m.pending)
	if n == 0 {
		m.setNotice(tuiNoticeInfo, "no pending changes")
	} else {
		m.setNotice(tuiNoticeInfo, fmt.Sprintf("%d pending change(s) — press a to apply", n))
	}
}

func (m *tuiModel) applyJob() *tuiJob {
	changes := m.pendingChanges()
	if len(changes) == 0 {
		return nil
	}
	cfg := m.cfg
	cmds := make([]string, 0, len(changes))
	for _, ch := range changes {
		verb := "disable"
		if ch.enable {
			verb = "enable"
		}
		cmds = append(cmds, "harnessator "+verb+" "+ch.ref)
	}
	return &tuiJob{label: "apply", cmds: cmds, fn: func(ctx context.Context) (string, error) {
		_ = ctx
		return tuiCaptureBytes(func(stdout, stderr io.Writer) int {
			for _, ch := range changes {
				args := []string{"--config", cfg, ch.ref}
				var code int
				if ch.enable {
					code = enableCmd(stdout, stderr, args)
				} else {
					code = disableCmd(stdout, stderr, args)
				}
				if code != 0 {
					return code
				}
			}
			return 0
		})
	}}
}

func (m *tuiModel) applyModalLines() []string {
	changes := m.pendingChanges()
	lines := []string{fmt.Sprintf("Apply %d pending change(s):", len(changes))}
	for i, ch := range changes {
		if i >= 8 {
			lines = append(lines, fmt.Sprintf("  … %d more", len(changes)-i))
			break
		}
		verb := "disable"
		if ch.enable {
			verb = "enable"
		}
		lines = append(lines, fmt.Sprintf("  %-7s %s", verb, ch.ref))
	}
	lines = append(lines, "Updates harnessator.toml selections; run setup to materialize harness files.")
	return lines
}

func (m *tuiModel) openApplyModal(title string, afterView *tuiView, quitAfter bool) *tuiJob {
	job := m.applyJob()
	if job == nil {
		m.setNotice(tuiNoticeInfo, "no pending changes")
		return nil
	}
	lines := m.applyModalLines()
	if afterView != nil {
		lines = append(lines, "Applying will switch view.")
	}
	if quitAfter {
		lines = append(lines, "Applying will quit harnessator tui.")
	}
	m.modal = &tuiModal{kind: tuiModalConfirm, title: title, lines: lines, job: job,
		afterView: afterView, quitAfter: quitAfter}
	return nil
}

func (m *tuiModel) sourceAddJob(f *tuiAddSourceForm) *tuiJob {
	url := strings.TrimSpace(f.url)
	ref := strings.TrimSpace(f.ref)
	name := strings.TrimSpace(f.name)
	manifest := strings.TrimSpace(f.manifest)
	cfg := m.cfg
	args := []string{"add", "--config", cfg}
	display := []string{"harnessator", "source", "add"}
	if ref != "" && ref != "main" {
		args = append(args, "--ref", ref)
		display = append(display, "--ref", ref)
	}
	if name != "" {
		args = append(args, "--name", name)
		display = append(display, "--name", name)
	}
	if manifest != "" {
		args = append(args, "--manifest", manifest)
		display = append(display, "--manifest", manifest)
	}
	args = append(args, url)
	display = append(display, url)
	return &tuiJob{label: "source add", cmd: strings.Join(display, " "), fn: func(ctx context.Context) (string, error) {
		_ = ctx
		return tuiCaptureBytes(func(stdout, stderr io.Writer) int {
			return sourceCmd(stdout, stderr, args)
		})
	}}
}

func (m *tuiModel) openAddSourceModal() *tuiJob {
	if m.busy {
		return nil
	}
	m.modal = &tuiModal{kind: tuiModalAddSource, title: "Add source repository",
		form: newTUIAddSourceForm()}
	return nil
}

func (m *tuiModel) submitAddSourceModal() *tuiJob {
	if m.modal == nil || m.modal.form == nil {
		return nil
	}
	f := m.modal.form
	if strings.TrimSpace(f.url) == "" {
		f.err = "git url is required"
		return nil
	}
	f.err = ""
	job := m.sourceAddJob(f)
	m.modal = &tuiModal{kind: tuiModalConfirm, title: "Add source",
		lines: []string{
			"Run: " + job.cmd,
			"Writes the source declaration; run setup afterwards to fetch and apply.",
		}, job: job}
	return nil
}

func tuiCaptureBytes(fn func(stdout, stderr io.Writer) int) (string, error) {
	var out, errb bytes.Buffer
	code := fn(&out, &errb)
	text := strings.TrimRight(out.String()+errb.String(), "\n")
	if code != 0 {
		if text == "" {
			text = fmt.Sprintf("exit status %d", code)
		}
		return text, fmt.Errorf("exit status %d", code)
	}
	return text, nil
}

func (m *tuiModel) triggerAction(key string) *tuiJob {
	if m.busy {
		return nil
	}
	switch key {
	case "s", "u":
		action := "setup"
		note := "Applies the plan: writes harness configs and harnessator.lock (idempotent)."
		if key == "u" {
			action = "update"
			note = "Re-resolves source refs and rewrites harnessator.lock; review the lock diff before committing."
		}
		job := m.actionJob(action)
		m.modal = &tuiModal{
			kind: tuiModalConfirm, title: "Confirm action",
			lines: []string{"Run: " + job.cmd, note}, job: job,
		}
		return nil
	case "v", "d":
		action := "verify"
		if key == "d" {
			action = "doctor"
		}
		return m.launch(m.actionJob(action))
	case "r":
		return m.launch(&tuiJob{label: "refresh", fn: func(context.Context) (string, error) { return "", nil }})
	case "S":
		job := m.actionJob("selfupdate")
		m.modal = &tuiModal{
			kind: tuiModalConfirm, title: "Confirm action",
			lines: []string{
				"Run: " + job.cmd,
				"Downloads the latest checksum-verified release and replaces this binary; restart harness wrappers afterwards.",
			}, job: job,
		}
		return nil
	case "w":
		return m.launch(m.whyJob())
	case "a":
		return m.triggerApply()
	}
	return nil
}

func (m *tuiModel) triggerApply() *tuiJob {
	if m.busy {
		return nil
	}
	switch m.view {
	case tuiViewComponents:
		return m.openApplyModal("Apply selection changes", nil, false)
	case tuiViewSources:
		return m.openAddSourceModal()
	}
	return nil
}

func (m *tuiModel) moveItem(delta int) {
	items := m.filteredItems()
	if len(items) == 0 {
		m.itemCursor = 0
		return
	}
	m.itemCursor += delta
	if m.itemCursor < 0 {
		m.itemCursor = 0
	}
	if m.itemCursor >= len(items) {
		m.itemCursor = len(items) - 1
	}
}

func (m *tuiModel) moveAction(delta int) {
	m.actionCursor += delta
	m.clampCursors()
}

func (m *tuiModel) moveSource(delta int) {
	m.sourceCursor += delta
	m.clampCursors()
}

func (m *tuiModel) scrollActivity(delta int) {
	m.activityScroll += delta
	if m.activityScroll < 0 {
		m.activityScroll = 0
	}
	w := m.width - 4
	if w < 10 {
		w = 10
	}
	total := len(m.activityWrapped(w))
	page := m.height - 6
	if page < 3 {
		page = 3
	}
	max := total - page
	if max < 0 {
		max = 0
	}
	if m.activityScroll > max {
		m.activityScroll = max
	}
}

func (m *tuiModel) handleEvent(ev tuiEvent) *tuiJob {
	if ev.kind == tuiMouseEvent {
		return m.handleMouse(ev.mouse)
	}
	return m.handleKey(ev)
}

func (m *tuiModel) handleKey(ev tuiEvent) *tuiJob {
	if ev.key == "ctrl+c" {
		m.quit = true
		return nil
	}
	if m.modal != nil {
		return m.handleModalKey(ev)
	}
	if m.filterMode {
		m.handleFilterKey(ev)
		return nil
	}
	if ev.key == "q" {
		return m.requestQuit()
	}
	// Any key clears a transient notice unless the handler replaces it.
	m.notice = ""

	if m.busy {
		switch ev.key {
		case "left", "h":
			m.switchView(m.view - 1)
		case "right", "l", "tab":
			m.switchView(m.view + 1)
		case "backtab":
			m.switchView(m.view - 1)
		case "1", "2", "3", "4":
			m.switchView(tuiView(ev.key[0] - '1'))
		case "?":
			m.modal = &tuiModal{kind: tuiModalHelp, title: "Help · keys & mouse"}
		}
		return nil
	}

	switch ev.key {
	case "?":
		m.modal = &tuiModal{kind: tuiModalHelp, title: "Help · keys & mouse"}
		return nil
	case "left", "h":
		return m.requestSwitch(m.view - 1)
	case "right", "l", "tab":
		return m.requestSwitch(m.view + 1)
	case "backtab":
		return m.requestSwitch(m.view - 1)
	case "1", "2", "3", "4":
		return m.requestSwitch(tuiView(ev.key[0] - '1'))
	case "/":
		m.switchView(tuiViewComponents)
		m.filterPrev = m.filter
		m.filter = ""
		m.filterMode = true
		m.itemCursor = 0
		return nil
	case "esc":
		if m.view == tuiViewComponents && m.filter != "" {
			m.filter = ""
			m.itemCursor = 0
		}
		return nil
	case "s", "u", "v", "d", "r", "S":
		return m.triggerAction(ev.key)
	case "a":
		return m.triggerAction("a")
	}

	switch m.view {
	case tuiViewDashboard:
		switch ev.key {
		case "up", "k":
			m.moveAction(-1)
		case "down", "j":
			m.moveAction(1)
		case "enter", "space":
			return m.triggerAction(tuiActions[m.actionCursor].key)
		}
	case tuiViewComponents:
		switch ev.key {
		case "up", "k":
			m.moveItem(-1)
		case "down", "j":
			m.moveItem(1)
		case "pgup":
			m.moveItem(-(m.height - 8))
		case "pgdown":
			m.moveItem(m.height - 8)
		case "home":
			m.itemCursor = 0
		case "end":
			m.itemCursor = len(m.filteredItems()) - 1
			m.clampCursors()
		case "enter", "w":
			return m.triggerAction("w")
		case "space":
			m.toggleSelected()
		}
	case tuiViewSources:
		switch ev.key {
		case "up", "k":
			m.moveSource(-1)
		case "down", "j":
			m.moveSource(1)
		case "pgup":
			m.sourceCursor = 0
		case "pgdown":
			if m.state != nil {
				m.sourceCursor = len(m.state.Sources) - 1
			}
			m.clampCursors()
		}
	case tuiViewActivity:
		switch ev.key {
		case "up", "k":
			m.scrollActivity(1)
		case "down", "j":
			m.scrollActivity(-1)
		case "pgup":
			m.scrollActivity(m.height - 8)
		case "pgdown":
			m.scrollActivity(-(m.height - 8))
		case "home":
			m.scrollActivity(100000)
		case "end":
			m.activityScroll = 0
		}
	}
	return nil
}

func (m *tuiModel) handleFilterKey(ev tuiEvent) {
	switch ev.key {
	case "esc":
		m.filter = m.filterPrev
		m.filterMode = false
		m.filterPrev = ""
		m.itemCursor = 0
	case "enter":
		m.filterMode = false
		m.filterPrev = ""
	case "backspace":
		if m.filter != "" {
			_, size := utf8.DecodeLastRuneInString(m.filter)
			m.filter = m.filter[:len(m.filter)-size]
		}
		m.itemCursor = 0
	case "ctrl+u":
		m.filter = ""
		m.itemCursor = 0
	case "up", "k":
		m.moveItem(-1)
	case "down", "j":
		m.moveItem(1)
	default:
		if ev.text != "" {
			if ev.key == "space" {
				m.filter += " "
			} else {
				m.filter += ev.text
			}
			m.itemCursor = 0
		}
	}
	m.clampCursors()
}

func (m *tuiModel) handleModalKey(ev tuiEvent) *tuiJob {
	if m.modal == nil {
		return nil
	}
	switch m.modal.kind {
	case tuiModalHelp:
		switch ev.key {
		case "esc", "?", "q", "enter", "space":
			m.modal = nil
		}
		return nil
	case tuiModalAddSource:
		return m.handleAddSourceKey(ev)
	}
	switch ev.key {
	case "y", "Y":
		return m.confirmModal()
	case "n", "N", "esc":
		m.modal = nil
		m.setNotice(tuiNoticeInfo, "cancelled")
	}
	return nil
}

func (m *tuiModel) handleAddSourceKey(ev tuiEvent) *tuiJob {
	if m.modal == nil || m.modal.form == nil {
		return nil
	}
	f := m.modal.form
	f.err = ""
	switch ev.key {
	case "esc":
		m.modal = nil
		return nil
	case "tab", "down":
		f.focus = (f.focus + 1) % 4
		return nil
	case "backtab", "up":
		f.focus = (f.focus + 3) % 4
		return nil
	case "enter":
		return m.submitAddSourceModal()
	case "backspace":
		cur := f.current()
		if *cur != "" {
			_, size := utf8.DecodeLastRuneInString(*cur)
			*cur = (*cur)[:len(*cur)-size]
		}
		return nil
	case "ctrl+u":
		*f.current() = ""
		return nil
	case "space":
		*f.current() += " "
		return nil
	default:
		if ev.text != "" {
			*f.current() += ev.text
		}
		return nil
	}
}

func (m *tuiModel) actionAt(x, y int) (string, bool) {
	for i := len(m.regions) - 1; i >= 0; i-- {
		r := m.regions[i]
		if x >= r.x1 && x <= r.x2 && y >= r.y1 && y <= r.y2 {
			return r.action, true
		}
	}
	return "", false
}

func (m *tuiModel) handleMouse(mm tuiMouse) *tuiJob {
	if mm.button == "wheelup" || mm.button == "wheeldown" {
		region, _ := m.actionAt(mm.x, mm.y)
		dir := -1
		if mm.button == "wheelup" {
			dir = 1
		}
		m.wheel(region, dir)
		return nil
	}
	if mm.button != "left" {
		return nil
	}
	act, ok := m.actionAt(mm.x, mm.y)
	if !ok {
		return nil
	}
	if m.modal != nil {
		switch act {
		case "modal:yes":
			return m.confirmModal()
		case "modal:no", "modal:close":
			m.modal = nil
		}
		return nil
	}
	m.notice = ""
	if strings.HasPrefix(act, "panel:") {
		return nil
	}
	switch {
	case strings.HasPrefix(act, "tab:"):
		if idx, err := strconv.Atoi(strings.TrimPrefix(act, "tab:")); err == nil {
			return m.requestSwitch(tuiView(idx))
		}
	case strings.HasPrefix(act, "action:"):
		key := strings.TrimPrefix(act, "action:")
		for i, a := range tuiActions {
			if a.key == key {
				m.actionCursor = i
				return m.triggerAction(key)
			}
		}
	case act == "addsource":
		return m.openAddSourceModal()
	case strings.HasPrefix(act, "item:"):
		if idx, err := strconv.Atoi(strings.TrimPrefix(act, "item:")); err == nil {
			m.itemCursor = idx
			m.clampCursors()
		}
	case strings.HasPrefix(act, "source:"):
		if idx, err := strconv.Atoi(strings.TrimPrefix(act, "source:")); err == nil {
			m.sourceCursor = idx
			m.clampCursors()
		}
	}
	return nil
}

func (m *tuiModel) wheel(region string, dir int) {
	// dir is +1 for wheel-up and -1 for wheel-down. List cursors move in
	// screen order; activity scroll counts lines up from the tail.
	listDir := -dir
	switch {
	case region == "panel:activity":
		m.scrollActivity(dir)
	case region == "panel:list":
		m.moveItem(listDir)
	case region == "panel:actions":
		m.moveAction(listDir)
	case region == "panel:sources":
		m.moveSource(listDir)
	case strings.HasPrefix(region, "item:"):
		m.moveItem(listDir)
	case strings.HasPrefix(region, "source:"):
		m.moveSource(listDir)
	case strings.HasPrefix(region, "action:"):
		m.moveAction(listDir)
	case m.view == tuiViewComponents:
		m.moveItem(listDir)
	case m.view == tuiViewSources:
		m.moveSource(listDir)
	case m.view == tuiViewActivity:
		m.scrollActivity(dir)
	case m.view == tuiViewDashboard:
		m.moveAction(listDir)
	}
}
