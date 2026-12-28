<div align="center">

<img src="assets/harnessator-logo.png" alt="harnessator" width="240" height="185"/>

# harnessator

### 🌐 [harnessator.org](https://harnessator.org) — showcases and workflows per audience

**Terraform for AI coding agents.**

Your whole team's AI coding setup, as code.
Rules, skills, MCP servers, models and endpoints - versioned in git,
reviewed in merge requests, pinned by digest, applied to every harness.

*one CLI · nine harnesses · three OSes · zero servers*

*created and maintained by [Roland Aigner](https://www.aignerdevelopment.com)*

</div>

---

Your engineers use Claude Code, Codex, opencode, Cursor, pi and
Antigravity. Each wants its own config file in its own folder, nobody's
setup matches anyone else's, the approved model list lives in a wiki
nobody reads, and "works on my machine" now applies to your agent
configuration too.

**harnessator is the missing package manager layer for AI coding
harnesses.** Declare once what your org-standard agent setup looks like -
which rules, which skills, which MCP servers, which models your LiteLLM
gateway actually serves - and *apply, verify and roll out that config to
every project, every harness and every OS, reproducibly.* The registry is
git. Access control, review and provenance come from your forge. There is
no server to run.

```sh
harnessator init --source https://git.acme.corp/ai/corp-tools.git --ref '~v1'
harnessator enable corp-tools:default
harnessator setup          # your targets configured, lockfile pinned, done
```

## What it does

|  |  |
|---|---|
| 📦 **Components as packages** | rules · skills · prompts · workflows · sub-agents · hooks · tools · MCP servers - each typed, tagged, addressed as `source:category/id`, distributed from normal git repos (manifests included, `harnessator source new` scaffolds one) |
| 🎯 **Nine harnesses, one source of truth** | honest per-harness adapters for **Claude Code, opencode, Codex, Antigravity, pi, Cursor, Gemini CLI, Copilot and Cline** (Windsurf planned): native slots where they exist, **loud skips** where they don't - never a silent drop |
| 🖥️ **Every OS** | Linux and macOS via symlinks; **Windows without admin** via NTFS junctions + digest-verified copies. Cross-build matrix is green in CI |
| 🔒 **Reproducible by construction** | committed `harnessator.lock` pins exact commits + sha256 content digests. `harnessator update` is a lockfile diff; review it like any dependency bump |
| 🏛️ **Org structure, not flat files** | five scope-layer files merge into one plan - corporate (`/etc/harnessator`), team, project, personal and per-project local (the task-toolchain switch); `--layer` routes writes, `harnessator layers` shows the merge, `why` names the introducing file |
| 🧑‍💼 **Model & endpoint governance** | first-class provider profiles (LiteLLM/OpenRouter/self-hosted gateways): approved model catalogs with aliases, endpoints keyed by API family rendered through per-harness governance dialects, **sub-agent model pinning** (the `CLAUDE_CODE_SUBAGENT_MODEL` problem, solved) |
| 🚪 **Two-way contribution** | edit a skill in a project (`harnessator dev`), keep working live and isolated, `harnessator contribute` pushes the branch and opens the MR - via `glab`/`az`/`gh` or a precise web URL. GitLab and Azure DevOps are first-class; GitHub lands with open-sourcing |
| ✅ **Staleness tripwire** | `harnessator sync --check` detects a moved lock offline (the applied-bytes stamp); post-merge hooks and the AGENTS.md preamble apply it before the next session spends tokens |
| ✅ **CI gate for agent config** | `harnessator verify` fails when installed state diverges from the lock - in CI, that's an auditable supply chain for your whole agent setup |
| 🔍 **Publish what you already have** | `harnessator scan` finds scattered skills/rules/prompts in project trees with cross-project *divergence* by digest and masked secret/path findings; `harnessator harvest` turns them into a validated, git-ready source repo - the drift you described, made visible and fixable in one command pair |
| 🖥️ **Beyond CLI** | `harnessator serve` = localhost web GUI (plan, provenance, governance, one-click lifecycle); `harnessator tui` = stdlib full-screen terminal dashboard (plan matrix, staged component toggles/apply, sources + add-source form, governance, activity, selfupdate action, cursor keys + mouse) |
| 🔑 **Secret-safe** | generated configs never contain a secret value: only *names* of env vars (`env_key = "LITELLM_API_KEY"`), following the repo-local `.devenvironment` convention |

## The ecosystem idea

harnessator is the tool; the *point* is the ecosystem. Team A builds a
great Jira skill. Team B shouldn't copy-paste it - they should
`enable` it from Team A's source repo, pinned, versioned, with the
option to contribute fixes back via MR. Corporate roots, team repos and
personal overlays all compose the same way. It's what npm did for
libraries, applied to the new artifact class every team is accumulating:
**agent configuration.** The registry is git, so adoption doesn't
require anyone to trust a new central service.

```
corporate source  ─┐
                   ├─► resolution (layers, profiles, precedence, provenance)
team source      ──┤        │
                   │        ▼
personal source  ──┘   lock (commits + digests)  ─►  adapters  ─►  your harness
```

## Install

```sh
# install or update (re-run any time; verifies sha256 against the release):
curl -fsSL https://raw.githubusercontent.com/aignerdevelopment/harnessator/main/install.sh | bash
```

```powershell
# Windows (PowerShell 5.1+; same checksum discipline):
irm https://raw.githubusercontent.com/aignerdevelopment/harnessator/main/install.ps1 | iex

# or via your package manager (same release bytes, same checksums):
brew install aignerdevelopment/harnessator/harnessator   # macOS / Linux
nix run github:aignerdevelopment/harnessator -- version  # nix flake
# Arch: harnessator-bin in the AUR (built from the release tarball)
```

Installs to `~/.local/bin` (no admin, no root). Pin with
`--version v1.2.0`, relocate with `--dir`. Prefer building from
source or plain downloads? [BUILDING.md](BUILDING.md). Same one-liners
work in the other direction: re-running *is* the update story -
or let the tool do it: `harnessator selfupdate` (verified, smoke-tested,
keeps the old binary as `*.old`).

## Quick tour

Copy-paste these four lines *now* — they run against the published
corpus, no account or registry needed. The footprint: your project's
generated harness folders plus read-only pinned checkouts in the
per-user store (`~/.harnessator`); delete both and nothing else moved.

```sh
mkdir try-harnessator && cd try-harnessator && git init -b main
harnessator init --targets claude,opencode \
  --source https://github.com/aignerdevelopment/agentictools.git .
harnessator enable agentictools:minimal
harnessator setup
```

Same shape for public skill libraries - Jesse Vincent's 15 superpowers
(TDD, debugging, planning; MIT) ride in as a pinned source too
([recipe](docs/guides/cookbook.md#how-do-i-consume-public-skill-libraries)).

The narrative version, with a corporate source and the dev/contribute
loop - same commands, real workflow:

```sh
harnessator init --source https://git.example.com/ai/corp-tools.git \
                 --ref '~v1' --targets opencode,claude .
harnessator enable corp-tools:default        # a governed profile of components
harnessator search jira                      # what exists across all sources?
harnessator why rule/security-baseline       # ...and why is it on?
harnessator setup                            # apply everywhere, write the lock

# improve a skill in place, isolated to this project, upstream the fix:
harnessator dev corp-tools:skill/jira-issue
harnessator setup                            # links now follow the overlay
$EDITOR ~/.harnessator/dev/corp-tools/skills/jira-issue/SKILL.md
git -C ~/.harnessator/dev/corp-tools commit -am 'assert AC coverage'
harnessator dev sync && harnessator contribute   # MR opened; merge; then:
harnessator update                               # flows back as a pinned change
```

### Terminal cockpit: `harnessator tui`

On a real terminal, `harnessator tui` opens a **stdlib-only full-screen
dashboard** over the same core as the CLI and web GUI — no third-party
TUI dependency, no server, alt-screen ANSI rendering with 256/16/plain
fallbacks:

```sh
harnessator tui                 # full-screen dashboard (TTY required)
harnessator tui --config path   # another project's harnessator.toml
```

- **Dashboard**: status chips (`lock current`/`STALE`/`no lock`, provider,
  targets, dev, warnings, doctor), Plan bars, target × category matrix,
  clickable Actions and Activity.
- **Components**: filter with `/`, inspect provenance/detail, and toggle
  active components with `Space` into staged pending changes (`+`/`-`).
  Press `a`, leave the tab, or quit with pending changes; the confirmation
  box applies the staged `harnessator enable/disable` commands (`y`) or
  keeps them (`n`).
- **Sources**: pins, commit, ref, dev overlay and governance; click
  `[ + ] Add source repository` (or press `a`) for the git URL/ref/name/
  manifest form followed by a confirmed `harnessator source add`.
- **Actions**: `s` setup, `u` update, `v` verify, `d` doctor, `r` refresh,
  `S` selfupdate, `w`/`Enter` why; mutations show the exact CLI command
  and confirm first. Outputs stream into the scrollable Activity tab.
- **Keys & mouse**: arrows/`j/k`/`h/l`, Tab/Shift-Tab, Enter/Space,
  PgUp/PgDn/Home/End, `1`–`4`, `?` help; click tabs, rows, actions and
  modal buttons; wheel scrolls lists/actions/activity.
- **Plain fallbacks**: non-TTY pipes/tests use the line menu;
  `HARNESSATOR_TUI_PLAIN=1` forces it on a terminal, `HARNESSATOR_ASCII=1`
  uses ASCII borders and `NO_COLOR` disables color. `tui` remains
  explicitly experimental under the v1 contract; every action mirrors the
  typed CLI. Full reference: [USAGE.md](USAGE.md).

## Docs

|  |  |
|---|---|
| **[USAGE.md](USAGE.md)** | every command, flag, format, sample |
| **[BUILDING.md](BUILDING.md)** | prerequisites, cross-OS builds, packaging, CI |
| **[man/harnessator(1)](man/man1/harnessator.1)** · [harnessator.toml(5)](man/man5/harnessator.toml.5) · [harnessator.lock(5)](man/man5/harnessator.lock.5) | the same, in your terminal (`make install-man`) |
| **[docs/guides/](docs/guides/README.md)** | start at [JOURNEYS](docs/guides/JOURNEYS.md) - four personas, four walks - then the task-shaped guides: first project, existing sprawl, gateway access, corporate rollout, honest security review |
| **[CHANGELOG.md](CHANGELOG.md)** | the development diary: why the tool is shaped the way it is |

## Status & roadmap

**Stable (v1.0.0 · current v1.2.0)** - the promise this README made through the whole
beta was *"nothing about daily use changes at 1.0 - only the word
beta disappears."* Today the word is gone, and the promise is checked:
the public surface is a golden-frozen contract
([Contract-v1](docs/wiki/Contract-v1.md)), the formats (source,
provider, lock) are frozen, the full lifecycle
(`init → enable → setup → dev → contribute → verify → update → sync`), nine
honest adapters, five scope-layer files, the registry index, the MCP
server, the enforcement gate and the package-manager routes
([harnessator.org](https://harnessator.org)) are implemented,
CI-tested and installable with one checksum-verified line. v1.2.0 adds
the stdlib full-screen `tui` cockpit (staged component toggles, source
add form, selfupdate action, mouse and cursor keys). Breaking
changes now follow the written amendment ritual; `tui` and `serve`
stay explicitly experimental (the contract names them); artifact
signing is a documented pending decision, not a quiet gap. Sharp
edges are still bugs waiting to be reported - that part of beta
culture never retires.

The dogfood is real: `harnessator.toml` and the committed `harnessator.lock`
at the root are maintained *with* harnessator, pinned to the published
corpus ([aignerdevelopment/agentictools](https://github.com/aignerdevelopment/agentictools)) -
clone this repo, run `harnessator setup`, and it reconstructs its own
harness configuration. `source/harnessator/` is a second public source
(`harnessator source add <clone-url> --manifest source/harnessator`) - the
multi-source example, shipped inside the product tree.

Shipped in v0.14.0-beta: **`harnessator provider import
<harness|*>`** - harvest for the provider layer: reads the live
configuration of installed harnesses (claude env block, opencode
provider map, codex model_providers - multiple profiles where the
harness allows multiple), writes them into a consumable source, and
NEVER lets a secret value cross the boundary (env-var names travel;
literal keys are reported, not copied). Unmapped harnesses say so in
one line - the phase-speak doctrine applied to import. The round trip
is now complete: work first, govern second. The previous round:
**`harnessator profiles`** - the groups a source declares, with wildcards expanded against reality and `[on]` markers; bare `enable <source>` now applies and ANNOUNCES the default profile (refusing with the list when there is no default). The round before: **`harnessator help`** - per-command deep
explanations in the CLI (`help <command>`) and the guided journeys
condensed to keystrokes (`help workflow [name]`), with a doctrine
turned mechanism: a drift test refuses any dispatch token without a
help topic and any guide without a workflow entry. The two rounds
before it brought **provenance that cannot lie** (origins verify the
donor commit contains what they claim, else mark it `(uncommitted)`;
`--require-committed` for strict CI) and the nesting warning for
sources created inside donor repos. Earlier still, the **expansion adapters** for Gemini CLI
(`.gemini/commands/*.toml`, `settings.json` mcpServers only when
harnessator owns the file, `GEMINI.md` managed block importing the
active index), GitHub Copilot (generated `.github/instructions/*.instructions.md`
with `applyTo`, prompts/agents, dual `.vscode/mcp.json` + `.mcp.json`)
and Cline (`.clinerules/` links, `.clinerules/workflows/`,
`.cline/agents/`, `.cline/mcp.json`) - nine targets now, same contract:
native slots where they exist, loud skips where they don't. Also:
the kickstart brief learned from its first external agent run (publish
without `--with-notes` once `rules/` exists - the fossil would otherwise
be heading-imported a second time). The previous round brought
**pointer sources** (`[content]` - the manifest
lives in YOUR repo, the bytes live in THEIRS, the lock pins both commits,
and the content is import-only by construction: `dev` refuses with the
sanctioned moves, consume-pinned/fork-to-tweak/PR-to-fix-for-everyone;
declaring `editable = false` does the same for direct sources whose
upstream you cannot push to). Borrowing without mirroring: pointing is
not redistributing - which is also the licensing answer. Earlier rounds
stand: the local-first registry index (`harnessator index`), the MCP
server (`harnessator mcp serve`), the offline enforcement gate
(`harnessator check` + hooks), five scope layers (`harnessator layers`),
forest-scale cold start (`harvest --recursive`), live discovery
(`[discover]`), the guided checkup (`harnessator tune`), in-place
checksum-verified updates (`harnessator selfupdate`); the one-liner installers are sha256-verified and
CI-tested against the live release; and public corpora are consumable as
pinned sources today ([superpowers](https://github.com/aignerdevelopment/superpowers),
[cursor-rules](https://github.com/aignerdevelopment/cursor-rules),
[copilot-skills](https://github.com/aignerdevelopment/copilot-skills)). Remaining on the
roadmap: the `harnessator.org` homepage,
expansion adapters (Windsurf; Gemini CLI, Copilot and Cline shipped in
v0.11.0-beta), governance dialects for the new nine, serve gallery view. Licensed under **Apache-2.0** (see
[LICENSE](LICENSE)) - **contributions, forks and loud opinions
welcome**: open an issue or a merge request.

## License

Apache License 2.0 - see [LICENSE](LICENSE) and [CONTRIBUTING.md](CONTRIBUTING.md).

## Why not…?

- *rulesync / AGENTS.md symlinking* - great converters; no registry, no
  locking, no org layers, no endpoints governance, no contribution loop.
  Interop is planned, not contested.
- *native plugin marketplaces (e.g. Claude Code)* - single harness by
  design; harnessator treats *all* harnesses as install targets.
- *vendoring one agent-config repo per project* - the thing you're
  already trying to avoid: it drifts. That's the whole point of pinning.
- *Terraform itself* - the analogy we own: same workflow (declarative
  config, reviewed lockfile, drift detection), none of the baggage -
  no cloud API, no provider plugins, no state backend. Git is the only
  server.

---

<sub>**v1.0**: the specs are frozen, the sharp edges are reported - pin
source refs with tags, read CHANGELOG.md before upgrading between them,
and keep `harnessator verify` in CI. The surface is a contract now:
additions arrive as minors, breaking changes require an announced
amendment.</sub>
