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
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"harnessator.org/harnessator/internal/app"
)

type tuiItem struct {
	Ref        string
	Category   string
	ID         string
	Source     string
	Reason     string
	Desc       string
	Path       string
	Targets    []string
	Tags       []string
	Skipped    bool
	SkipReason string
}

type tuiSource struct {
	Name            string
	Git             string
	Range           string
	Resolved        string
	SHA             string
	ContentGit      string
	ContentResolved string
	ContentSHA      string
	DevBranch       string
	ImportOnly      bool
}

type tuiState struct {
	Project       string
	ProjectName   string
	Branch        string
	Dirty         bool
	Targets       []string
	Templates     []string
	Counts        map[string]int
	Skipped       int
	Total         int
	Items         []tuiItem
	Sources       []tuiSource
	ProviderName  string
	ProviderModel int
	ProviderDef   string
	PolicyActive  bool
	PolicyStrict  bool
	PolicyAllowed int
	PolicySub     string
	Dev           map[string]string
	Warnings      []string
	LockFresh     bool
	LockHas       bool
	LockReason    string
	LockApplied   string
	DoctorCount   int
	Err           string
}

func tuiLoadState(ctx context.Context, cfg string) *tuiState {
	st := &tuiState{Counts: map[string]int{}, Dev: map[string]string{}}
	abs, err := filepath.Abs(cfg)
	if err != nil {
		st.Err = err.Error()
		return st
	}
	st.Project = filepath.Dir(abs)
	st.ProjectName = filepath.Base(st.Project)
	if st.ProjectName == "" || st.ProjectName == "." || st.ProjectName == string(filepath.Separator) {
		st.ProjectName = "project"
	}
	fresh, reason, _, applied := app.SyncStatus(st.Project)
	st.LockFresh, st.LockReason, st.LockApplied = fresh, reason, applied
	if _, err := os.Stat(filepath.Join(st.Project, "harnessator.lock")); err == nil {
		st.LockHas = true
	}
	st.Branch, st.Dirty = tuiGitInfo(st.Project)

	a, err := app.Open(ctx, cfg, app.ModeAuto)
	if err != nil {
		st.Err = err.Error()
		return st
	}
	st.Targets = append(st.Targets, a.Cfg.Targets...)
	st.Templates = append(st.Templates, a.Cfg.Templates...)
	for k, v := range a.Dev {
		st.Dev[k] = v
	}
	for _, c := range a.Plan.Enabled {
		st.Counts[c.Category]++
		it := tuiItem{
			Ref: c.QualifiedID(), Category: c.Category, ID: c.ID, Source: c.Source,
			Reason: c.Reason, Desc: c.Component.Description,
			Targets: append([]string{}, c.Component.Targets...),
			Tags:    append([]string{}, c.Component.Tags...),
		}
		if pin := a.Pins[c.Source]; pin != nil {
			it.Path = filepath.Join(pin.Dir, filepath.FromSlash(c.Component.Path))
		}
		st.Items = append(st.Items, it)
	}
	for _, s := range a.Plan.Skips {
		c := s.Choice
		st.Skipped++
		reason := s.Reason
		if s.Conflict != "" {
			reason += " (" + s.Conflict + ")"
		}
		it := tuiItem{
			Ref: c.QualifiedID(), Category: c.Category, ID: c.ID, Source: c.Source,
			Reason: c.Reason, Desc: c.Component.Description,
			Targets: append([]string{}, c.Component.Targets...),
			Tags:    append([]string{}, c.Component.Tags...),
			Skipped: true, SkipReason: reason,
		}
		if pin := a.Pins[c.Source]; pin != nil {
			it.Path = filepath.Join(pin.Dir, filepath.FromSlash(c.Component.Path))
		}
		st.Items = append(st.Items, it)
	}
	st.Total = len(st.Items)
	// Sort sources by configured order, falling back to name for deterministic
	// rendering when the manifest list is empty.
	for _, s := range a.Cfg.Sources {
		src := tuiSource{Name: s.Name, Git: s.Git, Range: s.Ref}
		if pin := a.Pins[s.Name]; pin != nil {
			src.Resolved, src.SHA = pin.Resolved, shortSHA(pin.SHA)
			src.ContentGit, src.ContentResolved = pin.ContentGit, pin.ContentResolved
			src.ContentSHA = shortSHA(pin.ContentSHA)
		}
		src.DevBranch = a.Dev[s.Name]
		src.ImportOnly = importBadge(a, s.Name) != ""
		st.Sources = append(st.Sources, src)
	}
	sort.SliceStable(st.Sources, func(i, j int) bool { return st.Sources[i].Name < st.Sources[j].Name })
	if a.GovProvider != nil {
		st.ProviderName = a.GovProvider.Name
		st.ProviderModel = len(a.GovProvider.Models)
		st.ProviderDef = a.GovProvider.DefaultModel
	}
	if a.GovPolicy != nil {
		st.PolicyActive = true
		st.PolicyStrict = a.GovPolicy.Strict
		st.PolicyAllowed = len(a.GovPolicy.Allowed)
		st.PolicySub = a.GovPolicy.SubagentModel
	}
	st.Warnings = append(st.Warnings, a.GovWarnings...)
	st.Warnings = append(st.Warnings, a.Plan.Warnings...)
	st.DoctorCount = len(a.DoctorProblems())
	return st
}

func tuiGitInfo(dir string) (string, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 900*time.Millisecond)
	defer cancel()
	out, err := exec.CommandContext(ctx, "git", "-C", dir, "rev-parse", "--abbrev-ref", "HEAD").Output()
	if err != nil {
		return "", false
	}
	branch := strings.TrimSpace(string(out))
	if branch == "" || branch == "HEAD" {
		return "", false
	}
	st, err := exec.CommandContext(ctx, "git", "-C", dir, "status", "--porcelain", "--untracked-files=no").Output()
	return branch, err == nil && strings.TrimSpace(string(st)) != ""
}
