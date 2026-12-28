// Copyright 2026 Roland Aigner (https://www.aignerdevelopment.com)
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"harnessator.org/harnessator/internal/app"
)

// setupGoverned gives a working governed project (agentictools fixture).
func setupGoverned(t *testing.T) (store string) {
	t.Helper()
	work := t.TempDir()
	store = filepath.Join(work, "store")
	url := mkSourceRepo(t) // before any chdir: it resolves testdata relative to cwd
	t.Setenv("HARNESSATOR_HOME", store)
	t.Setenv("HOME", filepath.Join(work, "home"))
	proj := filepath.Join(work, "proj")
	os.MkdirAll(proj, 0o755)
	t.Chdir(proj)
	// a git repo: hooks (local and shared) install beside .git, doctor
	// can ask git config - the real project shape
	git := exec.Command("git", "init", "-q", ".")
	git.Dir = proj
	if out, err := git.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	if code, _, out := runCLI(t, "", "init", "--targets", "claude", "."); code != 0 {
		t.Fatalf("init: %d %s", code, out)
	}
	if code, _, out := runCLI(t, "", "source", "add", url); code != 0 {
		t.Fatalf("source add: %d %s", code, out)
	}
	if code, _, out := runCLI(t, "", "enable", "agentictools-src:minimal"); code != 0 {
		t.Fatalf("enable: %d %s", code, out)
	}
	if code, _, out := runCLI(t, "", "setup"); code != 0 {
		t.Fatalf("setup: %d %s", code, out)
	}
	return store
}

func TestSyncTripwire(t *testing.T) {
	setupGoverned(t)

	// fresh right after setup (the stamp was just written)
	if code, _, out := runCLI(t, "", "sync", "--check"); code != 0 {
		t.Fatalf("expected current after setup, code %d: %s", code, out)
	}
	// current state is quiet-stable and JSON-valid
	code, out, _ := runCLI(t, "", "sync", "--check", "--json")
	var env struct {
		OK    bool   `json:"ok"`
		Stale bool   `json:"stale"`
		Lock  string `json:"lock"`
	}
	if code != 0 || json.Unmarshal([]byte(strings.TrimSpace(out)), &env) != nil || !env.OK || env.Stale || len(env.Lock) != 64 {
		t.Fatalf("json envelope wrong: code %d out %s", code, out)
	}

	// the lock MOVES (simulate a pull that changed it) -> stale
	lb, _ := os.ReadFile("harnessator.lock")
	os.WriteFile("harnessator.lock", append(lb, '\n'), 0o644) // new bytes => new hash
	code, _, out = runCLI(t, "", "sync", "--check")
	if code != 1 || !strings.Contains(out, "STALE") {
		t.Fatalf("want stale exit 1, code %d: %s", code, out)
	}

	// plain sync APPLIES (re-resolves the lock, rewriting the stamp);
	// after it the tripwire is green again
	if code, _, out := runCLI(t, "", "sync"); code != 0 {
		t.Fatalf("sync apply: %d %s", code, out)
	}
	if code, _, out := runCLI(t, "", "sync", "--check"); code != 0 {
		t.Fatalf("expected current after sync, code %d: %s", code, out)
	}
}

func TestSyncAGENTSGateText(t *testing.T) {
	setupGoverned(t)
	raw, err := os.ReadFile("AGENTS.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"sync --check", "STALE", "restart this session"} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("AGENTS.md preamble must carry %q:\n%s", want, raw)
		}
	}
}

func TestHookInstallAllKindsAndShared(t *testing.T) {
	setupGoverned(t)
	for _, kind := range []string{"post-merge", "post-checkout"} {
		if code, _, out := runCLI(t, "", "check", "--install-hook", kind); code != 0 {
			t.Fatalf("install %s: %d %s", kind, code, out)
		}
		raw, err := os.ReadFile(filepath.Join(".git", "hooks", kind))
		if err != nil {
			t.Fatalf("%s not written: %v", kind, err)
		}
		s := string(raw)
		if !strings.Contains(s, "harnessator sync") || !strings.Contains(s, "exit 0") {
			t.Errorf("post-* hook must sync-and-never-break-git: %s", s)
		}
		if fi, _ := os.Stat(filepath.Join(".git", "hooks", kind)); fi.Mode()&0o100 == 0 {
			t.Errorf("%s not executable", kind)
		}
	}

	// shared hook: tracked .githooks/, not .git/hooks; prints the
	// hooksPath instruction (the team-install answer)
	code, out, _ := runCLI(t, "", "check", "--install-hook", "pre-commit", "--shared")
	if code != 0 {
		t.Fatalf("shared install: %d %s", code, out)
	}
	if _, err := os.Stat(filepath.Join(".githooks", "pre-commit")); err != nil {
		t.Fatalf("shared hook not in .githooks: %v", err)
	}
	if !strings.Contains(out, "core.hooksPath") {
		t.Errorf("shared install must teach the one-time config: %s", out)
	}

	// doctor flags the wired-but-unconfigured shared hooks
	if _, out, _ := runCLI(t, "", "doctor"); !strings.Contains(out, "core.hooksPath") {
		t.Errorf("doctor must notice committed .githooks without hooksPath")
	}

	// remove reverses install, shared-aware
	if code, _, out := runCLI(t, "", "check", "--remove-hook", "pre-commit", "--shared"); code != 0 {
		t.Fatalf("shared remove: %d %s", code, out)
	}
	if _, err := os.Stat(filepath.Join(".githooks", "pre-commit")); err == nil {
		t.Error("shared hook not removed")
	}
	// grammar: unknown hook kind rejected
	if code, _, _ := runCLI(t, "", "check", "--install-hook", "post-rewrite"); code != 2 {
		t.Errorf("unknown hook kind must exit 2, got %d", code)
	}
}

// An untouched older entry file (byte-identical to a template we
// shipped) upgrades itself to the current template - the gate reaches
// installs that never changed it. A hand-touched file NEVER moves.
func TestEntryTemplateSelfUpgrade(t *testing.T) {
	dir := t.TempDir()
	prior := "# AGENTS.md\n\nThis project's AI-harness configuration is managed by harnessator.\nRead .harnessator/active.md and load only what it lists.\nChange harnessator.toml (not the generated artifacts), then run\n`harnessator setup` and restart the harness.\n"
	hand := "# AGENTS.md\n\nHand-written by a human with opinions.\n"
	os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte(prior), 0o644)
	os.WriteFile(filepath.Join(dir, "CLAUDE.md"), []byte("x\n"), 0o644)
	app.EnsureEntryFiles(dir)
	raw, _ := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	if !strings.Contains(string(raw), "sync --check") {
		t.Error("untouched prior template must self-upgrade to the gate")
	}
	// hand-touched file stays untouched
	os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte(hand), 0o644)
	app.EnsureEntryFiles(dir)
	raw2, _ := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	if string(raw2) != hand {
		t.Error("hand-written AGENTS.md was clobbered - never-overwrite violated")
	}
}
