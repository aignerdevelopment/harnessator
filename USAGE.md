# harnessator — usage

Complete reference for every command, flag, file format and environment
variable. Keep this file, [`BUILDING.md`](BUILDING.md), the
[man pages](man/) and [README.md](README.md) in sync with the tool —
enforced by `internal/cli/docs_test.go` (every command and flag must be
documented in **USAGE.md and the man pages** or CI fails).

- [Mental model](#mental-model)
- [Quick start](#quick-start)
- [Command reference](#command-reference)
- [File formats](#file-formats)
- [References and ids](#references-and-ids)
- [Ref expressions](#ref-expressions)
- [Provider & model governance](#provider--model-governance)
- [Dev & contribute workflow](#dev--contribute-workflow)
- [Environment](#environment)
- [Exit codes](#exit-codes)
- [CI integration](#ci-integration)
- [Troubleshooting](#troubleshooting)

## Mental model

```
sources            git repositories holding components, described by a
harnessator.toml   manifest. The registry IS git: access control, review
                   and provenance come from your forge (GitLab/Azure/GitHub).
components         typed units: rule, skill, prompt, workflow, agent, hook,
                   tool, mcp, provider, policy. Ids: <source>:<category>/<name>
layers             corporate → team → project → personal → local; each project config
                   selects components from any enabled source; precedence is
                   provenance-queryable (harnessator why)
pins               refs in your config are ranges; harnessator.lock pins exact
                   commits + content digests → reproducible, reviewable
store              ~/.harnessator/: read-only pinned checkouts + per-user dev
                   overlays; projects keep only committed config, lock and
                   generated (gitignored) .harnessator/ + adapter artifacts
adapters           honest per-harness renderers (opencode, claude, codex,
                   antigravity, pi, cursor, gemini, copilot, cline): native
                   slots where they exist, loud skips where they don't -
                   never silent drops
```

## Quick start

```sh
harnessator init --source https://git.example.com/ai/corp-tools.git --ref '~v1' \
                 --targets opencode,claude .
harnessator enable corp-tools:default          # a profile of the source
harnessator setup                              # resolve -> materialize -> lock
# restart your harness; it now follows the governed configuration
```

Day-to-day:

```sh
harnessator update          # re-resolve refs (pins move), rewrite lock
harnessator help workflow   # guided journeys condensed to keystrokes
harnessator doctor          # everything healthy? links, drift, gitignore
harnessator verify          # CI gate: exit!=0 when state diverges from lock
```

## Command reference

Global notes: lifecycle commands take `--config harnessator.toml` (path to
the project config; the directory containing it is the project root).
`--help` works everywhere.

### `harnessator version`
Prints `harnessator <version>`; `<version>` is stamped at build time via
`-ldflags -X harnessator.org/harnessator/internal/cli.Version=v...`
(see BUILDING.md), `dev` otherwise.

### `harnessator init [flags]` [dir]
Create a managed project: canonical `harnessator.toml`, a `.gitignore`
block for generated artifacts, and `AGENTS.md`/`CLAUDE.md` redirect entry
files (only if absent). `dir` defaults to `.` and is created if missing.

| flag | meaning |
|---|---|
| `--targets <csv>` | harnesses to render (default `opencode,claude`) |
| `--source <csv>` | git source URLs to declare up-front (names from repo basenames) |
| `--ref <expr>` | default ref for `--source` (default `main`) |
| `--manifest <path>` | sub-directory manifest applied to `--source` entries (multi-source repos) |
| `--force` | overwrite an existing `harnessator.toml` |

### `harnessator validate [flags] <file>...`
Schema-checks any harnessator.toml (source manifest or project config;
`kind` decides). Reports **all** problems at once, rejects unknown keys.

| flag | meaning |
|---|---|
| `--check-paths` | verify component paths exist relative to the manifest's directory |

With no arguments, validates `./harnessator.toml`.

### `harnessator sync [--check] [--json] [--quiet]`
The staleness tripwire and its own repair. Every real apply
(`setup`/`update`/`sync`) records an applied-stamp of the exact lock
bytes it applied; `sync --check` compares the CURRENT lock against
that stamp - offline, one hash, no store, no network. Stale means the
lock moved under you (a pull, a branch switch) without being applied.
Plain `sync` applies when stale (the non-interactive fetch+setup path)
and reminds you to restart RUNNING sessions, because rules are loaded
per session. Git `post-merge`/`post-checkout` hooks (see
`check --install-hook`) and the AGENTS.md session preamble call exactly
this. Exit 0 current, 1 stale or failed; `--json` is the stable
envelope `{ok,stale,reason,lock,applied}`. The layer contract, stated
plainly: **machine sync is owned by the machine (hooks + this
command); CI verifies the repository (setup + check).**

### `harnessator setup [flags]` / `harnessator update`
The full pipeline: fetch sources → resolve refs to commits → export
read-only checkouts into the store → compute the plan → run every target
adapter → write `.harnessator/active.md|json` → write `harnessator.lock`.
`update` is the same code path (re-resolving is the update). Ends with a
"restart your harness" note. Strict policy violations or invalid manifests
fail before anything is written.

| flag | meaning |
|---|---|
| `--dry-run` | print the plan and the would-write report; touch nothing |
| `--config <p>` | project config path (default `harnessator.toml`) |

While any source is in dev mode, setup rewires that source's links to the
overlay but **refuses to write the lock** (dev content must never be
pinned).

### `harnessator verify [--config <p>]`
Read-only CI gate: every locked checkout exists in the store with a valid
marker, and every locked component's content digest recomputes. Dev-mode
sources are skipped (their content is intentionally mutable).
Exit 1 on any `drift:` line.

### `harnessator doctor [--config <p>]`
Everything verify checks, plus: lock freshness vs fetched refs, expected
symlinks/generated files per adapter vs the real filesystem (missing,
wrong target, stray, blocked), `.gitignore` hygiene, and store-identity
aliasing (a configured source whose store clone tracks another
repository under the shared name). Lists problems and the one command
that fixes them.

### `harnessator help [<command> | workflow [<name>]]`
The "why and in which order" layer: per-command deep explanations
(`help harvest`, `help workflow pointers`) and the guided journeys
condensed from docs/guides to keystrokes. Doctrine, enforced by
`TestCommandHelpCoverage` + `TestWorkflowGuidesExist`: every dispatched
command ships a help topic and every actionable guide a workflow entry,
in the same change-set.

### `harnessator tune [--config <p>] [--check-only] [--no-probe] [--yes]`
The guided checkup-and-repair pass over the harness AND its models:
seven narrated phases (config, pins, auth, consistency, gateway probe,
model catalog, re-render) ending in a summary and the same final gate
`harnessator check` runs. It answers "does everything hold together -
and is the model catalog actually true?"

- **auth**: every env var the provider references must exist; a missing
  one gets the exact export line, and interactively a one-shot offer to
  paste a value for this run only - harnessator renders NAMES into
  configs and never stores, echoes or persists a value.
- **gateway probe**: each API style's live model list (`/models`) is
  fetched with the style's auth convention (Bearer for
  openai-compatible/responses, x-api-key for anthropic-compatible);
  rejections name the variable, unreachable prints URL/proxy hints.
- **catalog reconcile**: aliases whose real model vanished are
  candidates to drop, newly reachable ids to add (suggested alias per
  id, human-selectable). Applied changes never touch the pinned
  checkout: tune starts a `dev` overlay for the provider's source,
  edits the profile there (comments preserved, result re-validated by
  the parser before the rename), re-runs setup, and leaves upstreaming
  to `harnessator contribute`.
- **pins/re-render**: stale pins are offered as a full update pass; any
  accepted change re-applies materialization.

`--check-only` reports everything and changes nothing; `--yes` applies
without asking (CI/automation; add-selection defaults to all);
`--no-probe` skips the network phases offline. Exit 0 only when the
final gate is green.

### `harnessator selfupdate [--check-only]`
Checks the project's GitHub releases for a newer version and installs
it over the running binary - the scripted form of re-running the
installer. Trust chain identical to `install.sh`: the platform asset
must be listed with a matching sha256 in the release's
`checksums.txt`, and the freshly downloaded binary must pass a
`version` smoke test reporting the expected tag before anything is
swapped. The previous binary is kept as `<path>.old` (on Windows that
rename is also what makes replacing a running executable legal); a
failed verification or smoke test leaves the original untouched.
Latest-release resolution uses the API first and the unauthenticated
`releases/latest` redirect as fallback (rate-limit hardening).
`--check-only` prints current vs latest and exits 0 when up to date,
1 when an update is available. A `dev` build (no version stamp) is
refused with the install one-liner. Distinct from `harnessator update`,
which refreshes project *pins* - this refreshes the *tool*.

Bootstrap note: `selfupdate` exists from v0.6.0-beta onward - older
installs re-run the installer once to acquire it, and after that the
tool carries itself.

### `harnessator list [--all] [--config <p>]`
Enabled components with provenance (`template X +always`,
`select.rule.include`, …). `--all` also shows skips with their reason.

### `harnessator search <text> [--config <p>]`
Full-text search over all fetched sources (`on`/`off` prefix per hit marks
enablement). Exit 1 on no match — pipe-friendly.

### `harnessator index build|search|show`
Local-first registry over the store's pinned sources.
`harnessator index build` re-indexes the current project's sources into
one store-level cache (`~/.harnessator/cache/index.json`; foreign sources
keep their entries), then `harnessator index search [--category <c>] <text>`
and `harnessator index show <ref>` answer **without project context** -
no lock, no network, no fetch. Rebuildable data: safe to delete, the
provenance columns carry git/ref/sha per entry. Exit 1 on no match.

### `harnessator check [flags]`
Offline CI enforcement gate: lock pins only (never
fetches), one exit code for pipelines. Checks strict model policy,
lock/checkout digest integrity, installed-state drift and store-identity
aliasing (a pinned source whose store clone was fetched from a different
URL than the config declares) in one command.
Flags: `--json` (machine-readable `{"ok":…,"problems":[…],"warnings":[…]}`),
`--quiet` (silent unless failing), `--install-hook pre-commit|pre-push|post-merge|post-checkout`
/ (add `--shared` to install into the TRACKED `.githooks/` directory instead of the
per-machine `.git/hooks` - commit it, then once per machine
`git config core.hooksPath .githooks`; `doctor` notices when the directory is committed
but the config is not) /
`--remove-hook …` (managed `.git/hooks/` wrapper running `check --quiet`,
skipping when the repo has no `harnessator.toml`; refuses to clobber or
delete foreign hooks). `verify` stays the human-facing command; `check`
is the automation surface.

### `harnessator mcp serve [--config <p>]`
Read-only MCP server over stdio (newline-delimited JSON-RPC 2.0, protocol
`2024-11-05`) — an agent inside a configured project can query its *own*
harness config: `search`, `list_active`, `why`, `component_content`
(pinned store checkout, traversal-safe), `policy_status`. Mutations stay
CLI-only. Harness wiring ships as an `mcp` component in
`source/harnessator/` (claude/opencode/codex configs).

### `harnessator scan [flags] <path>...`
**Read-only** cold-start report: points at
projects or loose directories and shows which agent-configuration content
is scattered there — what `harnessator harvest` (later slices) could turn
into publishable sources. Recognizes content through the adapter-owned
`Recognize` layer (same package as the writers, symmetry-tested), so
layout truth exists once. Default path `.`.

| flag | meaning |
|---|---|
| `--json` | emit the stable JSON envelope instead of the text report |
| `--recursive` | descend each path (bounded) and scan every directory that smells like an agent-config project |

The donor vocabulary covers adapter-managed locations (`.claude/skills`,
`.cursor/rules/**` — nested groups included, ids get a group prefix,
`.opencode/skill`, `.agents/skills`, …), corpus-convention pile
directories (`skills/`, `rules/`, `agents/`, `commands/`, `prompts/`,
`workflows/`), and loose `.mdc` files directly at a scanned root. With
`--recursive` a single argument may be the parent folder of all your
checkouts.

Scan also *explains its silences*: a **near-miss** line appears when a
directory almost matches a known layout - an orphaned skill pile (skill
directories directly inside `.agents/`, where the canonical spot is
`.agents/skills/`), or a lookalike name like `.codex-tmp` that no tool
reads - each naming the concrete fix. And scan is `terraform import`
for agent config: an **unmanaged** root holding agent-note files
(`AGENTS.md`, `CLAUDE.md`, `GEMINI.md`, `QWEN.md`, `.cursorrules`)
reports each as a residual *import candidate* - hand-written note files
are rule content wherever they sit; only harnessator's OWN generated
pointers (managed trees) stay invisible, since ordinary root files like
README never are residuals. A newline-joined list passed as ONE
argument (the shell `"$dirs"` pitfall) is split into the intended roots
instead of failing as one impossible path.

The text report lists, per root: components found (category, id, digest,
sanitize hits with `file:line`), **residuals** (files that sit inside a
recognized agent directory but match no shape - each with the reason,
the last mile between "0 components" and "here is what to change"),
*linked* entries (symlinks pointing into a harnessator store or
elsewhere — never harvested), and whether the root is already managed. Below the roots, **clusters** group same-id
components across roots: `identical` (safe dedupe candidates) or
`DIVERGENT` — the "team skill improved in one project, stale in three"
problem made visible, by digest, in seconds. Sample:

```
$ harnessator scan ~/work/projA ~/work/projB ~/loose-skills
…
clusters (same component in multiple places):
  skill    jira-issue        DIVERGENT (2 variant(s))
      sha256:ab12cd34e5f6…  /home/u/work/projA/.claude/skills/jira-issue
      sha256:ff00ee11dd22…  /home/u/work/projB/.claude/skills/jira-issue
  prompt   review            identical (1 variant)
      sha256:12ab34cd56ef…  /home/u/work/projA/.claude/commands/review.md
                           … /home/u/work/projB/.claude/commands/review.md
$ harnessator scan --json . | jq '.clusters | length'
```

The `--json` envelope (`schema`, `generated`, `roots[]`, `clusters[]`) is
versioned and stable: a later `harnessator status <dir>` and the web GUI
sprawl view consume the identical structure. Sanitize findings are
report-only, always masked, and never rewritten automatically.
Beyond directories, config-embedded components are lifted too: MCP
servers in `.mcp.json` / `.cursor/mcp.json` / `.agents/mcp_config.json`
/ `opencode.json` `"mcp"` / codex `config.toml`, and claude hook scripts
referenced from `settings*.json` (canonicalized before digesting, so the
same server in different harness styles collapses to one component).
Exit codes: 0 when the scan completed (findings are not failures), 1 on
unreadable paths, 2 on usage errors.

### `harnessator harvest [flags] <path>...`
Turns scan candidates into a **publishable source repository**.
Never modifies inputs. Every divergence,
sanitize finding and invalid id is collected and **aborts before any
write** (all-or-nothing). Identical copies merge silently; divergent
copies need `--prefer`; a `--into` re-run is idempotent (digest-matching
components are skipped and the manifest stays byte-stable). The written
manifest self-validates; new sources get `git init` + first commit
automatically. A new `--name` creates its directory (parents included)
up front; if the roots hold nothing recognizable, harvest aborts with a
pointer to `scan`'s residuals and the guided tail - no empty source
repo, no half-written tree, no directory created.

| flag | meaning |
|---|---|
| `--name <id>` | new source id; created as `./<id>` (a path is accepted; its base name becomes the package id) |
| `--into <dir>` | extend an existing source directory instead of creating one |
| `--prefer newest\|largest` | resolve divergent copies by newest mtime / largest size |
| `--dry-run` | print the write plan (add/skip-identical per component); write nothing; may run without `--name`/`--into` (plan in memory) |
| `--recursive` | each path is a tree: harvest every project discovered under it (same bounded descent as `scan --recursive`), deduplicating by content digest across the whole forest |
| `--with-notes` | also import agent-note files (`AGENTS.md`, `CLAUDE.md`, `GEMINI.md`, `QWEN.md`, `.cursorrules`) at the roots: each rule is one top-level heading section (verbatim, fence-aware, CRLF-safe); an unstructured note imports as ONE verbatim rule; origin records `FILE § heading`; a dead-end abort (nothing recognizable) always lists this ramp plus the paste-ready agent prompt for the judgment cases |
| `--require-committed` | strict provenance: refuse to publish any component whose donor files differ from the HEAD recorded in its origin (uncommitted edits, untracked files, wholly new skill directories) - the claim "harvested from `url@sha:path`" must be reproducible from `sha`. The default mode publishes but marks such origins `url@sha (uncommitted):path`, and the summary counts them - the sleipniterm lesson: an agent-authored donor is normally dirty at harvest time, and silently claiming the pre-extraction commit was a provenance lie. CI-gate teams pass this flag; permissive runs keep the honest label. Committing the donor afterwards does NOT rewrite earlier origins (they stated the harvest-time truth); new harvests from the now-clean repo claim the commit plainly || `--allow-hits` | publish despite sanitize findings — only after reviewing them; findings are always reported pre-abort |
| `--commit <dir>` | ratify guided edits: re-validate `<dir>` through the full gates and commit it (agent drafts, tool judges) |
| `--adopt` | after publishing, turn each donor **project** into a consumer: canonical config, gitignore/entry files, materialized links — but an original is replaced **only after a digest proves byte-identical content**; divergent originals are kept and reported, existing generated files backed up as `*.pre-adopt` |

When entries match no rule, harvest writes `<output>/harvest-report.json`
(residual paths + reasons, plus external symlinks as context) and prints
the guided-tail pointer. The `harnessator-harvest` skill — shipped from
this repo's `source/harnessator/` manifest — works through the report by
classifying (never obeying!) residual content, then
`harnessator harvest --commit` ratifies the result. A fully converged
re-run removes the stale report.

Placement: skills → `skills/<id>/`, prompts → `prompts/<id>.md`,
workflows → `workflows/<id>.md`, rules → `rules/<id>.md` (cursor `.mdc`
files are **lifted**: frontmatter/marker stripped, `globs`/`alwaysApply`
captured as `hint.cursor` — exact round-trip with the cursor adapter),
agents → `agents/<target>/<id>.md`, hooks → `hooks/<target>/<id>.ts`,
tools → `tools/<id>.ts`. **Config-embedded components**: MCP
servers in `.mcp.json`, `.cursor/mcp.json`, `.agents/mcp_config.json`,
`opencode.json` `"mcp"` and codex `config.toml` `[mcp_servers]` are
normalized to a canonical server shape *before* digesting (so the same
server written in three harness styles is one component), and placed into
the shared `mcp/servers.json` convention with all per-target shapes
regenerated; claude hook commands referencing in-project scripts lift the
script to `hooks/shared/<file>` plus a `hooks/claude/settings.hooks.json`
template rewritten to the `{{HARNESSATOR_SOURCE}}` placeholder. Secrets
inline in server env/headers surface as sanitize hits. Components get
`origin` provenance - machine-neutral labels: donor remote URL + commit
(`https://host/repo@abc123...:skills/name`) when the donor lives in a
git repo, else donor-dir-relative paths, never absolute paths from your
machine. A donor's LICENSE/NOTICE files are **carried into the published
source** (MIT-style attribution must travel with the copy), the package
`license` and `homepage` fields are filled from what was found, and a
donor with no license file at all prints an ATTENTION line before you
publish. A new source gets a `default` profile selecting everything.

```sh
harnessator harvest --name team-tools ~/work/projA ~/work/projB ~/loose-skills
harnessator harvest --into ~/repos/team-tools --prefer newest ~/work/projC  # extend
harnessator harvest --dry-run .                                              # just look
```

### `harnessator kickstart [--force] [path...]`
Leaves `HARNESSATOR-KICKSTART.md` beside unmanaged note files: a
self-contained agent brief - live scan findings (note files, decoded
heading counts, near-misses, already-publishable components), the
mission for the agent (split by concern, sanitize secrets *and list
what was removed*, order identity/safety first, never edit the fossil),
and the exact gate commands the tool owns. Hand it to any harness
agent: "Work through HARNESSATOR-KICKSTART.md - report before changing
anything." The agent drafts, the tool ratifies, you decide. Existing
briefs are never clobbered without `--force`; regenerate to refresh
the findings.

### `harnessator info <ref> [--config <p>]`
One component: source + pin, absolute store path, provenance reason,
targets, tags, declared capabilities, description.

### `harnessator why <ref> [--config <p>]`
Why a component is enabled or skipped, incl. which template selects it.

### `harnessator enable <ref> [flags]` / `harnessator disable <ref>`
Mutate the project config canonically (rewrites the file — hand-written
comments are not preserved; re-read after!).

- `<source>:<profile>` → add/remove a **template**
- `<cat>/<id>` or `<source>:<cat>/<id>` → `select.<cat>.include` (enable)
  or `.exclude` (disable)
- `<source>` (bare, no profile) → enables the source's **`default`**
  profile - or its **sole** profile - and announces the choice; several
  profiles without a `default` refuse with the list (`harnessator
  profiles <source>` shows them all). Never a guess, always a statement.

### `harnessator profiles [target]` (alias: `groups`)
Answer **"what would I actually apply?"** before anything lands in your
harnesses - profiles (the source's word) are the groups (yours):

```
harnessator profiles                       # all configured sources
harnessator profiles agentictools          # each profile's REAL membership
harnessator profiles agentictools:minimal  # one profile, expanded
harnessator profiles https://github.com/…/agentictools   # before declaring!
harnessator groups agentictools:minimal  # the alias, for humans
```

Wildcards are resolved against the live component set (a profile
declaring `skill = "*"` shows WHICH skills that is today), sizes are
printed per profile, currently-enabled templates show `[on]`, `always`
rules are labeled, and ids a profile names that the source lacks are
flagged `!!` instead of silently dropped. URL mode fetches the manifest
into the store and reports - the only writes are store clones, nothing
project-level. This exists because trusting a source should not require
reading a manifest first.

`disable` refuses components marked `always` (resolve keeps them anyway —
better to fail loudly). Both print "run harnessator setup to apply".

| flag | meaning |
|---|---|
| `--config <p>` | project config path |

# `--manifest` selects a **sub-directory manifest for multi-source
repos** — source identity is the triple `(git, ref, manifest)`, so one
repository can host several independent sources (harnessator's own skills
ship exactly this way: `--manifest source/harnessator`).

### `harnessator source new [flags]`
Scaffolds a **new component source repository** (the old `harnadd` idea):
manifest + starter rule (self-validated via `--check-paths`), category
directories, README/AGENTS, `git init` + first commit.

| flag | meaning |
|---|---|
| `--name <id>` | **required** — source/package/repository name |
| `--dir <p>` | target directory (default `./<name>`) |
| `--remote gitlab\|azure\|github` | also create the remote via `glab`/`az`/`gh` if present |
| `--description <text>` | package description |

### Which harness is "the" harness? None - and `provider show` proves it
A provider profile is harness-NEUTRAL: endpoints keyed by API style plus
a model catalog. Each target harness renders that ONE truth through its
own dialect (claude speaks anthropic-compatible, opencode either, codex
the openai families, cursor/copilot none - server-side). `provider use`
selects the truth for the PROJECT (all its harnesses at once);
`provider show` now prints the resolution per target, including honest
"cannot speak this profile" lines. There is no per-target provider
override by design: two gateways in one project would be two truths -
if a real need emerges, that is a design decision (one project per
gateway), not a flag. Import asymmetry: `provider import <harness>`
names the DONOR harness (whose live config to read); the target is
never a harness, it is the profile every harness shares.

### `harnessator provider modelupdate <harness>... | "*" | --all [--dry-run]`
The inverse sweep of `import`: asks the gateways in each harness's OWN
config what they actually serve RIGHT NOW, then refreshes the harness
config to match. Keys are resolved exactly the way the harness
resolves them at its own launch: `{env:VAR}` and `{file:PATH}` (or
`file:`/`file://`) references are EVALUATED, not sent verbatim; inline
values are used as-is; opencode's auth store is consulted; and
claude's `apiKeyHelper` is EXECUTED - the very command claude runs
every launch, so no new trust boundary is crossed, its stdout becomes
the key in memory, and even on failure only the exit code is
reported, never any output. A reference that resolves to nothing is
reported as broken - the raw reference string is never sent as a
bearer token, and there is no silent fallback. A key is used for the
probe and never printed, logged or copied:

```
harnessator provider modelupdate opencode          # explicit
harnessator provider modelupdate "*"               # quoted star
harnessator provider modelupdate --all             # shell-proof star
harnessator provider modelupdate opencode --dry-run  # just the diff
```

| flag | meaning |
|---|---|
| `--verbose` | full id lists instead of capped summaries (10 names per line) |
| `--allow-removals` | cross the mass-removal guard (see below) - use only when you have confirmed the removals are real |

The **mass-removal guard**: one real-gateway dry-run taught this the hard way - when a
gateway's id namespace (`openrouter/deepseek/v4`) differs from a config's short names
(`deepseek-v4`), the naive diff proposes deleting hundreds of perfectly good catalog
entries on a naming technicality. modelupdate now refuses when removals would cut more
than 25% (and 20+) of a catalog, prints `MASS REMOVAL REFUSED` with the counts, and
its refusal carries the paste-ready next commands - inspect with
`harnessator provider modelupdate <harness> --verbose --dry-run`, apply
only for confirmed deprecations with `harnessator provider modelupdate
<harness> --allow-removals`. Output lines cap at 10 ids with
`... N more (--verbose)` - diffs are summaries, lists are opt-in. The refusal
names BOTH honest readings - a renamed id namespace, or a gateway mapping that
genuinely serves less (you know which) - and the verification command comes
before the opt-in. Gateways refusing
unauthenticated probes get one honest line naming the credential SOURCE (never a
value). Pagination is walked where the gateway exposes it (`next_url`/`next`,
`has_more`+`next_cursor`); an enumeration that cannot be completed WITHOLDS all
removals (additions still apply) - an id that was never enumerated is unknown,
not deprecated - and the model the config currently runs on is never removed,
whatever the diff says.

The walkable version of this whole layer - import, modelupdate, the
guard, credential references, the harness matrix:
`docs/guides/dev/handling-harnesses-models-and-providers.md`.

Per provider it reports `+ added / - no longer served / = kept`, then:
**APPLIED in place** (the write is confined to the provider's model
list: entry-attached comments move with their entries, everything
else in the file is byte-identical; a result that fails verification
falls back to a full rewrite - which DOES lose comments and says so;
a timestamped backup is written either way), **DRY RUN**, or **report-only** with the reason. Report-only
is a property of the harness, not a failure: claude selects by tier
(it has no catalog to write), codex's TOML carries hand comments a
rewrite would eat, native surfaces (gemini) and moving schemas (cline
global state) are deliberately not rewritten in v1. Managed artifacts
(`.opencode/opencode.json` and anything harnessator renders) are
REFUSED - their truth lives in a profile source; fix it there, or run
`tune`. No argument refuses with the lesson: there is no "current
harness" - a project targets many.

When the refreshed truth should become governance (pinned, reviewable,
lock-visible) rather than a live-config edit: `provider import` the
same harness and `setup` - modelupdate keeps your harnesses honest
today, import makes them auditable forever.

### `harnessator provider import <harness>... | * [flags]`
**harvest for the provider layer**: reads the LIVE configuration of
installed harnesses and writes provider profiles into a source -
governance starts from what already works.

| flag | meaning |
|---|---|
| `--name <dir>` | new source directory to create (default `provider-imports`); becomes a git repo with one commit |
| `--into <dir>` | extend an existing non-pointer source instead |
| `--dry-run` | plan only - writes nothing, not even a directory |
| `--all` | every installed harness - the **shell-proof spelling** of `"*"` |

A bare `*` is a trap: the shell expands it into the directory listing
before harnessator sees a thing (a real report: 27 `unknown harness
"README.md"` lines). The command detects that ambush, explains it, and
offers the three working spellings: `import "*"`, `import --all`, or
explicit names. `--all` and quoted `"*"` are exactly equivalent.

Mapping (v1): **claude** (`~/.claude/settings.json` env block ->
anthropic-compatible endpoint + modelSettings catalog), **opencode**
(`~/.config/opencode/opencode.json{,c}` or `./opencode.json{,c}` - BOTH
the documented `provider`/npm/options schema AND the live
`providers`/package/settings one; JSONC fully tolerated: line and block
comments outside strings, trailing commas; `{env:VAR}` -> `auth_env`;
feral model ids sanitized to safe, unique TOML aliases), **codex** (`~/.codex/config.toml`
`[model_providers.*]` - again one per section, `wire_api` chat/responses
-> style, `env_key` -> `auth_env`). Multiple profiles are imported
because the harnesses allow multiple; selection stays yours
(`provider use`). Harnesses without an honest mapping SAY SO in one line
(copilot/cursor: server-side; cline: state can embed secret values;
gemini/antigravity/pi: not mapped yet) - the phase-speak doctrine,
applied to import. **Secret values never cross**: env-var names are
imported; a `{file:PATH}` reference is named by its PATH (the path is
not the secret) with the ramp to make it governable - point a
variable at it and set `auth_env`; a literal `apiKeyHelper` or
hardcoded key is reported as a finding and left in place (consider
rotating it - a helper with an embedded secret is exactly the rule-07
shape). (modelupdate EXECUTES what import only REPORTS: import lifts
truth into governance, governance authenticates via env names.) Next steps printed:
`source add` -> `provider use` -> `harnessator tune --yes`.

### `harnessator provider use|show|none`
Provider/model governance selection (see [governance](#provider--model-governance)).

```
harnessator provider use <source>:<provider-id>   # set [provider].profile
harnessator provider show                         # current profile + catalog + effective policy
harnessator provider none                         # clear the selection
```

### `harnessator dev <target> [--branch <b>]` and friends
Turns **this project** onto a writable overlay of one source — isolated:
every other project keeps using the pinned read-only checkout.

```
harnessator dev <source> | <source>:<cat>/<id> [--branch <b>]  # start (branch default harnessator/dev/<user>)
harnessator dev status                    # overlays, branch, dirty state
harnessator dev sync [source]             # fetch + rebase onto origin/<ref> (branch refs)
harnessator dev drop <source> [--force]   # unwire + remove overlay (refuses dirty/unpushed unless --force)
```

Implementation: git worktree-free local clone of the store repo, branched
at the pinned commit, `origin` rewired to the real remote so plain git
pushes work. Bindings live in `.harnessator/dev.json` (gitignored).

| flag | meaning |
|---|---|
| `--branch <b>` | dev branch name (start) |
| `--force` | drop anyway despite dirty/unpushed state |
| `--config <p>` | project config path |

### `harnessator contribute [source] [flags]`
For each active dev overlay (or the named one): refuses uncommitted
changes — commit natively in the overlay first — then
`git push -u origin <branch>` and opens the MR/PR through a thin host
layer: `glab` / `az` / `gh` when installed, otherwise it prints the exact
forge URL. Nothing else is host-specific.

| flag | meaning |
|---|---|
| `--title <t>` | MR/PR title (default `harnessator(<source>): dev updates`) |
| `--body <b>` | description |
| `--target-branch <b>` | override the target |
| `--config <p>` | project config path |

After merge: `harnessator update` pulls it into your pinned checkout.

### `harnessator serve [--port <p>] [--config <path>]`
Localhost web GUI — **binds 127.0.0.1 only**, no auth (loopback *is* the
boundary). One page: pins, plan with provenance, governance, dev state,
warnings; buttons for setup/update/verify/doctor streaming the human
report back. API: `GET /api/state`, `POST /api/action {"action":"setup|update|verify|doctor"}`.

### `harnessator tui [--config <path>]`
Interactive terminal cockpit over the same core. On a real TTY it opens a
stdlib full-screen ANSI dashboard (no third-party TUI dependency): status
chips (lock freshness, provider, targets, warnings/doctor), Plan bars,
target × category matrix, Actions and Activity; tabs for Dashboard,
Components (filter + provenance detail), Sources (pins + governance) and
the full Activity log.

Keys: `←/→` or `Tab` switch views, `↑/↓` / `j/k` move, `PgUp/PgDn` and
`Home/End` page/jump, `Enter`/`Space` activate, `/` filter components,
`1`–`4` jump to a tab, `←`/`→`/`h`/`l` cycle views, `?` help (including
the lock/status legend), `q`/`Ctrl+C` quit.

Actions: `s` setup, `u` update, `v` verify, `d` doctor, `r` refresh,
`S` selfupdate, `w`/`Enter` why on a component. In Components, `Space`
toggles the selected component into a staged pending change (`+` pending
enable, `-` pending disable) instead of executing enable/disable
immediately; `a`, leaving the Components tab, or quitting with pending
changes opens the confirmation box and applies the staged
`harnessator enable/disable` commands on `y`. In Sources, `a` or the
clickable `[ + ] Add source repository` button opens a form for git URL,
ref, name and manifest, then confirms the `harnessator source add`
command. Mutating actions show the exact command and require `y`/`n`;
command output streams into Activity.

Lock status chips: `lock current` means the bytes of `harnessator.lock`
match the applied stamp written by the last setup/update/sync (the same
offline check as `harnessator sync --check`); `lock STALE` means the lock
moved since apply (for example after a pull or branch switch); `no lock`
means `harnessator.lock` is missing. `setup`/`sync` apply the current
lock, while `update` re-resolves refs and moves the lock.

Mouse: click tabs, action rows, component/source rows, the Add source
button and modal buttons; wheel scrolls lists, actions and activity (SGR
+ X10 reporting).

Pipes and tests automatically fall back to the line menu over the same core:
`[s]etup [u]pdate [v]erify [d]octor [l]ist [e]nable <ref> [x]disable <ref> [w]hy <ref> [q]uit`.
`HARNESSATOR_TUI_PLAIN=1` forces that menu on a real terminal;
`HARNESSATOR_ASCII=1` (or `TERM=dumb`) uses ASCII borders/glyphs; `NO_COLOR`
disables color. Layout and key/mouse handling remain explicitly experimental
under Contract v1; every action mirrors the typed CLI.

## File formats

### `harnessator.toml` — project config (committed)

```toml
kind = "project"
schema = 1
personal = "~/.harnessator/personal.toml"   # optional local fallback layer

targets   = ["opencode", "claude"]          # from: opencode claude codex antigravity
                                            #       pi cursor gemini copilot cline
                                            #       (supported); windsurf (planned)
templates = ["corp:default", "devops:jira-flow"]   # profiles to expand

[[source]]
name  = "corp"
git   = "https://git.example.com/ai/corp-tools.git"
ref   = "~v1.2"          # tag range or branch (see Ref expressions)
layer = "corporate"      # ascending precedence: corporate|team|project|personal|local

[[source]]
name  = "roland"
git   = "https://git.example.com/users/roland/tools.git"
ref   = "main"
layer = "personal"

[[source]]
name     = "harnessator"
git      = "https://git.example.com/tools/harnessator.git"
ref      = "~v1"
manifest = "source/harnessator"   # sub-dir manifest: multi-source repos

[select.skill]                                # per-category refinement
include = ["corp:example-skill", "draft/*"]   # "*" selects all; bare id binds
exclude = ["corp:slack-skill"]                 #  first source (sorted)

[provider]
profile = "corp:provider/litellm-acme"        # see governance

[policy]
profiles = ["corp:policy/models-approved"]    # listed order = override order

[corporate]                                   # advisory client-side; enforced by CI
allowlist = ["https://git.example.com/ai/**", "https://git.example.com/users/**"]
lock-mode = "strict"                          # strict|soft
```

Top-level scalars **must** precede `[[source]]` (TOML scoping; the loader
rejects the misplaced-scalar trap with `unknown keys: [source.targets …]`).

### `harnessator.toml` — source manifest (in every component repo)

```toml
kind = "source"
schema = 1

[package]
name = "corp-tools"                # how refs address it: corp-tools:rule/x
description = "…"
license = "Apache-2.0"

[[source]]                         # a source may import child sources
name = "team-devops"
git  = "https://git.example.com/ai/devops-tools.git"
ref  = "~v0.3"

[profiles.default]                 # named selections consumed via templates
rule  = ["security-baseline", "git-workflow"]
skill = ["*"]

[component.rule."security-baseline"]
path        = "rules/security-baseline.md"
description = "…"
tags        = ["core", "security"]
always      = true                 # rules only: cannot be disabled
targets     = ["claude", "opencode", "cursor"]  # empty = every target
capabilities = ["network"]         # declared risk surface: network|exec|fs
requires     = ["hooks"]           # needed harness feature (loud skip if absent)

[component.rule."security-baseline".hint.cursor]  # per-adapter hints
globs        = ["**/*.go"]
always-apply = true

[component.mcp."jira"]
path = "mcp/servers.json"          # multi-server convention: one file,
key  = "jira"                      # one component per server via key
```

#### Live discovery (`[discover]`, source format v1.1, `schema = 2`)

A manifest can register content **families** instead of enumerating
components - the file then never goes stale, because it copies nothing:

```toml
kind = "source"
schema = 2

[package]
name = "superpowers"

[discover]
skill = "skills/*"                 # every sub-directory of skills/ that
                                   # contains SKILL.md becomes a skill;
                                   # description read from its frontmatter

[profiles.default]
skill = ["*"]                      # select everything, discovered or not
```

Rules: the pattern must be one repository-relative directory plus `/*`;
discovery runs at load time in every consumer (nothing is cached in the
manifest); an explicitly declared component always wins over its
discovered twin (so you can add `tags`/`targets`/`always` per id while
still auto-registering the rest). v1.1 discovers **skills**; other
categories stay explicit until there's a real second consumer. A
manifest using `[discover]` with `schema = 1` is rejected - old
binaries must not silently see an empty component list. This is what
makes third-party pointer manifests drift-proof (the superpowers
bridge's manifest is 20 static lines and has never needed an edit for
an upstream release).

#### Pointer sources (`[content]`, source format v1.2, `schema = 3`)

A manifest can serve content from ANOTHER repository: the paperwork
(`[discover]`, tags, profiles, explicit curation) lives in your repo,
the bytes live upstream, and nothing is copied:

```toml
kind = "source"
schema = 3

[package]
name = "acme-skills"

[content]
git = "https://github.com/obra/superpowers"   # their repo, their bytes
ref = "~v7"                                   # same grammar as any ref

[discover]
skill = "skills/*"       # evaluated against THEIR tree

[profiles.default]
skill = ["*"]
```

The lock pins **both** commits (`sha` + `content_sha`), `update`
resolves and refreshes both, `check` verifies both trees offline, and
component digests trace the CONTENT commits - one honest diff per
upstream release, zero sync toil in between. Pointer content is
**import-only by construction**: `dev` refuses with the sanctioned
moves (consume pinned / harvest a fork you own / PR upstream), list
and `info` carry the `(import-only)` badge, and every component path -
discovered or explicit - resolves against the content tree. An old
binary reading `schema = 3` fails loudly (`unknown keys`), never
half-interprets it. For a NON-pointer source you cannot push to,
declare it: `editable = false` on the project's `[[sources]]` entry -
same refusal, same badge, consumer-declared instead of structurally
derived. Declaring `editable = true` on a pointer is an error: their
bytes are never yours; that is the deal. Pointing is not copying -
which is also the licensing answer (a bridge may point where mirroring
was refused).


### `harnessator.lock` (committed, generated — never hand-edited)

```toml
# harnessator.lock - generated by "harnessator update"; do not edit.
schema = 1

[[source]]
name = "corp"; git = "…"; range = "~v1.2"; resolved = "v1.2.3"; sha = "40-hex"
# pointer sources carry the SECOND pin:
content_git = "…"; content_range = "~v7"; content_resolved = "v7.0.2"; content_sha = "40-hex"

[[component]]
id = "corp:rule/security-baseline"; source = "corp"
sha = "40-hex"; digest = "sha256:…"   # stable content hash of the component path
```

`verify` re-digests everything (both trees, for pointers); edits in
the store are drift. Lock files
are byte-stable → clean diffs → reviewable config drift.

### `.harnessator/` in your project (gitignored, generated)

| file | purpose |
|---|---|
| `active.md` | agent-facing index: load ONLY these (the redirect entry into everything) |
| `active.json` | machine-readable plan snapshot |
| `dev.json` | dev-overlay bindings `{source:{branch}}` |
| `tools/<id>/` | link-farm mirrors of directory tools |
| `pi/<source>/` | generated pi-package farms |

### `harnessator.toml` — provider profile (source component `providers/*.toml`)

```toml
name          = "litellm-acme"
default_model = "big"                 # alias or concrete id of [models]
auth_env      = "LITELLM_API_KEY"     # NAME fallback for every style

[models]                              # the approved catalog
big   = "claude-sonnet-5"
fast  = "claude-haiku-5.5"

[styles.openai-compatible]            # one endpoint per API family (>= 1)
base_url = "https://litellm.acme/v1"

[styles.anthropic-compatible]         # gateways expose both families at
base_url = "https://litellm.acme/anthropic"   # different paths
auth_env = "ANTHROPIC_KEY"            # optional per-style override
```

Known API families: `openai-compatible`, `anthropic-compatible`,
`openai-responses`. Endpoints are keyed by **protocol family, not harness
product** — each target's governance *dialect* picks the first family it
can speak (table below). The old product-keyed blocks (`[opencode]`,
`[claude]`, `[codex]`) are rejected as unknown keys.

### policy component (`policies/*.toml`)

```toml
reason         = "approved catalog"
strict         = true               # default true
allowed        = ["big", "smart"]   # aliases or concrete ids (both spellings match)
subagent_model = "big"              # pinned into claude (CLAUDE_CODE_SUBAGENT_MODEL)
```

## References and ids

| form | resolves to |
|---|---|
| `skill/example` | category + component id (bare → first declaring source, sorted by name) |
| `corp:skill/example` | exact source + component |
| `example` | category discovered via fetched manifests (unambiguous or error) |
| `corp:default` | profile "default" of source corp → template |

## Ref expressions

| ref | meaning |
|---|---|
| `main`, `dev`, `v2-migration` | branch name (follows HEAD on update) |
| `*` / `any` | newest non-prerelease tag |
| `1.2.3`, `v1.2` | exact tag (partial = `.0` filled) |
| `~v1.2` | `>=1.2.0, <1.3.0` |
| `~1` | `>=1.0.0, <2.0.0` |
| `^v1.2.3` | `>=1.2.3, <2.0.0` (`^0.y.z` → within minor; `^0.0.z` → within patch) |
| `>=1.2 <2` | conjunction (space or comma) |

Prerelease/build tags never match (plain-release policy for corporates).
`dev sync` requires a branch ref; tag-range sources sync by
contribute + `update`.

## Scope layers

Up to five files - all sharing the project schema - merge into one
effective config, in ascending precedence:

| layer | file | owner |
|---|---|---|
| corporate | `/etc/harnessator/config.toml` (Windows: `%ProgramData%\harnessator\config.toml`) | IT / config management |
| team | `<project>/harnessator.team.toml` | domain owners, committed to the repo |
| project | `<project>/harnessator.toml` | the repository itself |
| personal | `~/.harnessator/personal.toml` | one developer, machine-wide |
| local | `<project>/.harnessator/local.toml` | one developer, THIS project (gitignored) |

Merge semantics: targets and sources union (same source name with two
git URLs is a hard conflict, never a silent pick); templates and select
entries concatenate in layer order; the highest layer naming a `provider`
wins; `policy.profiles` concatenate; the corporate allowlist unions and
any `lock-mode = "strict"` wins. Layers add and steer - they never
silently delete structure. `enable`, `disable` and `source add` route
their writes with `--layer`; provenance names the introducing file
(`[via team]` in `why`/`list`).

### `harnessator layers`
Lists every scope-layer path, present or absent, and what it contributes
(sources, templates, includes/excludes, provider/policy/corporate
markers) - the merge made visible, no hand-reading of five files.

## Provider & model governance

Selection: `[provider].profile` (or `harnessator provider use`); exactly one
enabled provider component may also be auto-adopted, ambiguous selection
warns. Policies: `[policy].profiles` in listed order, later wins per key;
`strict` defaults **true**.

Enforcement: happens inside every command (via the core `Open`) — a strict
violation blocks `setup`/`list`/`doctor` alike with a `model policy
violations (strict)` error; soft violations warn. Rules validated:
allowed entries exist in the catalog; `default_model` and `subagent_model`
are allowed (alias↔concrete both accepted).

Rendering goes through governance *dialects* (`internal/dialect`): a
target has governance iff a dialect is registered for it, and each dialect
picks the first endpoint style it can speak — a profile exposing no
speakable style is a loud skip, never a silent drop.

| target | style priority | what governance renders |
|---|---|---|
| opencode | openai-compatible → anthropic-compatible | `provider` block in `opencode.json` (npm package chosen by style, `baseURL`, `apiKey: "{env:NAME}"`) + `model` default + models map **narrowed to allowed** — the picker itself is the enforcement |
| claude | anthropic-compatible only | `settings.local.json` env: `ANTHROPIC_BASE_URL`, `ANTHROPIC_MODEL`, `ANTHROPIC_DEFAULT_SONNET/OPUS_MODEL`, `ANTHROPIC_SMALL_FAST_MODEL` (tier-alias mapping) and **`CLAUDE_CODE_SUBAGENT_MODEL`** — kills the "sub-agents on an unapproved model" collision |
| codex | openai-compatible → openai-responses | managed block: `model_provider`, `model`, `[model_providers.*]` (`base_url`/`env_key`/`wire_api`: `chat` vs `responses`) |
| pi | no dialect yet | loud skip — endpoint file shape unverified in 1.3.0 |
| cursor | no dialect yet | loud skip — model control is server-side (Team/Enterprise) |
| antigravity | no dialect yet | loud skip |
| gemini | no dialect yet | loud skip - `settings.json` is the human's model config; harnessator only manages `mcpServers` in a settings.json it owns |
| copilot | no dialect yet | loud skip - model control is GitHub-side |
| cline | no dialect yet | loud skip - provider config lives in `~/.cline/data/settings/`, outside the repo |

Secret values **never** appear in configs, the store, lock or generated
artifacts — only env-var names; supply them via environment
(`.devenvironment/env.local.sh` convention).

## Dev & contribute workflow

```
$ harnessator enable corp:skill/my-skill && harnessator setup
$ harnessator dev corp:skill/my-skill
  overlay: ~/.harnessator/dev/corp  branch: harnessator/dev/roland
$ harnessator setup          # THIS project now links into the overlay;
                             # every other project untouched; lock not written
$ cd ~/.harnessator/dev/corp
$ $EDITOR skills/my-skill/SKILL.md
$ git commit -am "make skill assert AC coverage"     # native git workflow
$ harnessator dev sync && harnessator contribute
  corp: MR created (via glab) - branch harnessator/dev/roland
$ ...merge... && harnessator update                  # back to pinned, lock moves
$ harnessator dev drop corp
```

## Environment

| variable | meaning |
|---|---|
| `HARNESSATOR_HOME` | relocate the store (default `~/.harnessator`) |
| `HARNESSATOR_TUI_PLAIN` | any non-empty value forces the line menu instead of the full-screen TUI |
| `HARNESSATOR_ASCII` | any non-empty value renders the TUI with ASCII borders/glyphs |
| provider `auth_env` names (rendered per harness, e.g. codex `env_key`) | e.g. `LITELLM_API_KEY` — consumed by the harness, never by harnessator |
| git auth | standard git mechanisms for the configured URLs (`credential.helper store`, SSH keys, …). Private https sources need a helper configured, else `harnessator setup` fails with git's own message |

## Exit codes

| code | meaning |
|---|---|
| 0 | success |
| 1 | failure (validation, policy violation, drift, git error) |
| 2 | usage error (bad command/flags) |

## CI integration

```yaml
# .gitlab-ci.yml — the gate that makes "works on my machine" impossible
verify:
  image: golang:1.27
  script:
    - go build -o /tmp/harnessator ./cmd/harnessator   # or download a release
    - /tmp/harnessator verify
```

`verify` checks committed lock vs content digests; combined with protected
branches + MR review of lockfile diffs you get auditable agent-config
supply chain, no server component required.

## Troubleshooting

| symptom | fix |
|---|---|
| `no harnessator.toml … run harnessator init` | you're not in a managed project |
| `git clone … could not read Username` | configure `git config --global credential.helper store` (or an SSH URL) |
| `ref "~v9" matches no tag` | source has no release in range; `harnessator source list` shows pins; adjust ref or tag the source |
| `digest drifted` in verify | pinned checkout edited (or store corrupted) — `harnessator update` re-exports; investigate who edited |
| `blocked by non-link file` in doctor | a human file sits at a managed link path — move it, then re-setup |
| `stray managed symlink` | leftovers from a renamed source/older tooling — `harnessator setup` (managed dirs reset each run) |
| harness doesn't see skills | restart it; check `.harnessator/active.md` lists the component |
| claude sub-agent on wrong model | enable a policy with `subagent_model` + provider; re-setup |
| `no provider profile selected` warning | policy is set but provider isn't: `harnessator provider use <source>:<id>` |
| pi ignores everything | first run needs project trust — approve the project in pi |
