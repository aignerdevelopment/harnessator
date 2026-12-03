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
	"flag"
	"fmt"
	"io"
	"path/filepath"

	"harnessator.org/harnessator/internal/app"
)

// syncCmd is the staleness tripwire and its own repair: the applied
// stamp records which lock bytes were last applied, so a pull or
// branch switch that moved the lock is detected OFFLINE in one hash
// - and `sync` then applies, non-interactively, before any agent
// session spends tokens on stale rules.
func syncCmd(stdout, stderr io.Writer, args []string) int {
	fs := flag.NewFlagSet("sync", flag.ContinueOnError)
	fs.SetOutput(stderr)
	checkOnly := fs.Bool("check", false, "report staleness only, apply nothing")
	jsonOut := fs.Bool("json", false, "machine-readable envelope {ok,stale,reason,lock,applied}")
	quiet := fs.Bool("quiet", false, "print nothing while current")
	projectFile := fs.String("config", "harnessator.toml", "project config file")
	if err := parseFlags(fs, args); err != nil {
		return 2
	}

	dir := filepath.Dir(absOr(*projectFile))
	fresh, reason, lock, applied := app.SyncStatus(dir)

	if *jsonOut {
		fmt.Fprintf(stdout, `{"ok":%v,"stale":%v,"reason":%q,"lock":%q,"applied":%q}`+"\n",
			fresh, !fresh, reason, lock, applied)
		if fresh {
			return 0
		}
		return 1
	}
	if fresh {
		if !*quiet {
			fmt.Fprintf(stdout, "sync: current (applied %s)\n", applied)
		}
		return 0
	}
	if *checkOnly {
		fmt.Fprintf(stderr, "sync: STALE - %s\n", reason)
		return 1
	}

	fmt.Fprintf(stdout, "sync: %s\napplying...\n", reason)
	a, err := app.Open(context.Background(), *projectFile, app.ModeFetch)
	if err != nil {
		fmt.Fprintf(stderr, "sync: fetch failed - %v\nyour config stays STALE; retry online or run harnessator setup\n", err)
		return 1
	}
	log := indentWriter(stdout)
	if err := a.Setup(context.Background(), false, log); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintln(stdout, "\nsync: applied - restart any RUNNING harness session to pick up the new rules (they are loaded per session)")
	return 0
}
