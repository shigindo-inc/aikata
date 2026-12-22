---
project: aikata
status: draft
version: 0.0.1
updated: 2026-12-22
audience: [human, agent]
---

# Changelog

All notable changes to **aikata** are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

Commit messages follow [Conventional Commits](https://www.conventionalcommits.org/);
see [AGENTS.md](./AGENTS.md) for the project-specific rules.

## [Unreleased]

## [0.20.0] - 2026-12-22

**aikata replaces a project file whole.** `sync`, `fill`, `generate`,
`init --force` and `enable` write a temporary file and rename it into place,
so a crash or Ctrl-C can no longer leave a document empty or cut short. They
also refuse to write through a symbolic link that leads outside the project.

The new `tidy-working-state` skill turns a `docs/tasks/current.md` that has
grown into a log back into working state, writing only what you approve.

### Added

- New skill `tidy-working-state`. When `docs/tasks/current.md` has grown
  into a log, it sorts each section into keep, move to its owning document,
  or remove, shows the diff, and writes only what you approve.
  `track-context` hands over to it when `aikata doctor` warns about the
  file ([ADR 0062](./docs/adr/0062-tidy-the-working-state-with-a-skill.md)).

### Changed

- The memory `README.md` template no longer says "Distill". It asks for
  the conclusion and a pointer to where the detail lives (an ADR, a PR, a
  commit, or a date), so a memory entry leads back to the original record.

### Fixed

- `aikata sync`, `fill`, `generate`, `init --force` and `enable` replace a
  file whole: they write a temporary file next to it and rename it into
  place. Before, they truncated the file and then wrote it, so a crash or
  Ctrl-C in between could leave a document empty or cut short. A file keeps
  its permissions, and a symbolic link still points to the same file.
- aikata refuses to write a project file whose real location, after its
  symbolic links are followed, is outside the project. Before, a link in a
  cloned repository (for example `.aikata/manifest.yaml` or `AGENTS.md`
  pointing at a file in your home directory) made `sync` or `fill` overwrite
  that file.

## [0.19.0] - 2026-12-22

**`aikata sync` merges line by line.** When you and a template changed
different lines of a file, the file gets both changes. Conflict markers go
only around lines that both changed. The first `sync` converts
`.aikata/manifest.yaml` to a format that v0.18 and older cannot read, so
update aikata wherever the project is synced, CI included. That first run can
still show a file you edited as one whole conflict.

`aikata generate` no longer replaces a `CLAUDE.md` that it did not write, and
release binaries are built with Go 1.27.

### Added

- `aikata doctor` warns when `docs/tasks/current.md` was last updated more
  than 30 days ago, or has more than 200 lines
  ([ADR 0057](./docs/adr/0057-check-the-working-state-file.md)).
- `aikata doctor` checks the links in every document it validates, not only in
  `AGENTS.md`. A broken link outside `AGENTS.md` is a warning, so
  `doctor --strict` can now fail where it passed before.
- `aikata doctor --context` lists every file Claude Code loads at session
  start: `.claude/CLAUDE.md`, the rules in `.claude/rules/`, and `AGENTS.md`
  when Claude Code reads it directly. It warns when Claude Code ignores
  `AGENTS.md`, for example because of a personal `CLAUDE.local.md`
  ([ADR 0059](./docs/adr/0059-list-every-claude-code-instruction-file.md)).

### Changed

- **BREAKING**: `aikata sync` converts `.aikata/manifest.yaml` to version 2,
  which aikata v0.18 and older cannot read. Everyone who works on the project,
  and its CI, needs the new version. Until the conversion, `aikata enable`
  and `aikata fill` stop and ask you to run `aikata sync`
  ([ADR 0061](./docs/adr/0061-manifest-holds-the-template-text.md)).
- `aikata sync` merges line by line. When you and a template changed different
  lines of a file, the file gets both changes and the new status `merged`.
  Conflict markers go only around lines that both changed, and show the old
  template text. Files that you had edited before the conversion can still
  conflict as a whole once.
- `aikata sync --accept-conflict` also accepts a file in which you kept the
  old template text.
- Release binaries are built with Go 1.27. Go 1.24, used until v0.18.1, no
  longer gets security fixes. Building from source needs Go 1.27 or later.
- The `AGENTS.md` templates and the `track-context` skill name one owner for
  `docs/tasks/current.md`, so that parallel sessions do not all edit it. Open
  questions now go to the maintainer instead of this file.
- The `AGENTS.md` templates say what to do when an ADR and the code differ: an
  accepted ADR is a decision, not proof that the code follows it
  ([#154](https://github.com/shigindo-inc/aikata/issues/154)).
- The git workflow guide says how to check that a branch was merged before you
  delete it. `git branch --merged` does not list squash-merged branches.
- `aikata sync --preset`, `--lang`, and `--with-monorepo` save the setting
  they change, and `sync` names it. The help said that they apply to one run,
  but later runs used them too. Add `--dry-run` to try one without writing
  ([ADR 0058](./docs/adr/0058-sync-options-change-the-project.md)).
- Every command takes the document language from `.aikata/aikata.yaml`. An
  edit there now takes effect on the next `aikata sync`.

### Removed

- `aikata sync --stack`. It had almost no effect. Edit `stacks` in
  `.aikata/aikata.yaml`, or run `aikata enable stack <name>`.

### Fixed

- `aikata doctor` no longer reports an error right after
  `aikata init --scope minimal`. The `README.md` of that scope had no
  frontmatter.
- `aikata generate` without `.aikata/aikata.yaml` tells you to run
  `aikata fill`. It told you to run `aikata init`, which does not help in a
  project created with `--scope minimal`.
- `aikata generate` no longer replaces a `CLAUDE.md` or
  `.cursor/rules/main.mdc` that aikata did not generate. Running it after
  `aikata fill` in a repository with a hand-written `CLAUDE.md` erased that
  file without a warning. When `CLAUDE.md` was a symbolic link to `AGENTS.md`,
  it erased `AGENTS.md`. It now writes nothing, names the paths, and exits
  with code 2
  ([ADR 0060](./docs/adr/0060-generate-replaces-only-its-own-files.md)).
- After `aikata sync --lang ja`, `aikata enable` no longer writes English
  documents.
- `aikata sync` rejects `--preset minimal` and unknown languages instead of
  saving them.
- `aikata doctor` no longer warns about a missing status line in a new Japanese
  ADR. `aikata new adr` now writes `**Status**: Proposed` there too, and
  `doctor` and `aikata list adrs` also read `**ステータス**` lines and values
  such as `採用 (Accepted)`.
- `aikata doctor` and `aikata map` no longer read links shown in code as real
  links, and understand link titles, `<...>` destinations, percent-encoding,
  and links that start with `/`.
- The `migrate-structure` skill no longer sends the agent to a
  `docs/layout.md` that is not part of the installed skill. The skill has the
  common cases itself and links to the full layout on GitHub.
- A guide added with `aikata enable stack` stays managed. The next
  `aikata sync` used to drop it from the manifest, so it got no more template
  updates. If that happened to you, `sync` picks the guide up again. If you
  edited it, `sync` reports one conflict
  ([#210](https://github.com/shigindo-inc/aikata/issues/210)).

## [0.18.1] - 2026-12-21

**An update no longer drops your lines from `.gitignore`.** Patterns added
inside the aikata block, such as those for credential files, used to
disappear without a message. Run `aikata sync` once after the update; it
also refreshes a comment in the block.

### Fixed

- `aikata sync`, `aikata fill`, and `aikata init --force` no longer remove
  lines that you or an agent added inside the aikata block of `.gitignore`.
  They move the lines below the block and name them
  ([ADR 0056](./docs/adr/0056-keep-lines-added-inside-the-managed-block.md)).
- The comment in that block no longer suggests removing lines to commit the
  generated files, because an update puts them back. Add a line such as
  `!CLAUDE.md` below the block instead.

## [0.18.0] - 2026-12-21

**`aikata sync` stops reporting conflicts that only the date caused.** A
conflict in one file also no longer makes unedited files conflict on a
later run. The Claude Code plugin skills load their instructions again, and
a project can declare its git workflow in `.aikata/aikata.yaml`.

### Added

- **`git.mode` in `.aikata/aikata.yaml`** declares the most a project's
  git workflow allows: `direct`, `branch`, or `worktree`. Choose it with
  `aikata enable workflow git --mode <mode>` (default `branch`); change it
  later by editing the value and running `aikata sync`. The git guide
  renders the rules of the declared mode. The mode is a declaration:
  aikata does not enforce it. Projects that declare no mode see no change
  ([ADR 0053](./docs/adr/0053-git-workflow-mode.md)).

### Changed

- `aikata doctor` accepts a `Deprecated` ADR without a replacement when its
  status line gives the reason, for example
  `Deprecated — the feature was removed`. A bare `Deprecated`, or one with
  only a date, is still an error.

### Fixed

- `aikata init` no longer prompts, and then fails with `unexpected EOF`,
  when stdin is `/dev/null`. It runs non-interactively, as its help says.
- `aikata doctor --context` says that user-level files such as
  `~/.claude/CLAUDE.md` and `~/.codex/AGENTS.md` are not counted.
- The monorepo guide covers apps that are separate git repositories, where
  the root rules may not reach a session.
- Claude Code plugin: `/aikata:manage-docs`, `/aikata:refresh-docs`, and
  `/aikata:migrate-structure` load their skill again. A command of the same
  name hid each skill, so the agent got a one-line pointer instead of the
  instructions. The commands are gone and the names stay the same. If you
  installed the plugin by copying it, delete the old `commands/` directory
  ([ADR 0055](./docs/adr/0055-skills-are-the-plugin-entry-points.md)).
- `aikata list adrs` no longer takes a date-named document linked from a
  status line, such as `../research/2026-11-23-notes.md`, for ADR 2026.
- Running `aikata enable` or `aikata fill` before `aikata sync` no longer
  hides a pending template change. Both used to record the new template as
  the baseline of a file they left untouched, so sync kept the old text as
  a user edit. A file with local edits and a pending template change now
  reports a conflict instead of dropping the change silently
  ([ADR 0053](./docs/adr/0053-git-workflow-mode.md)).
- `aikata sync` no longer reports a conflict in an edited file, or rewrites
  an unedited one, only because the template was rendered on a later day.
  An unedited file keeps its `updated:` date until its template changes
  ([ADR 0054](./docs/adr/0054-sync-ignores-render-date.md)).
- A conflict in one file no longer leaves the other files with a stale
  baseline, which made files nobody had edited conflict on a later run
  ([ADR 0054](./docs/adr/0054-sync-ignores-render-date.md)).

## [0.17.0] - 2026-11-27

**See which decisions still apply and which instructions agents load.**
`aikata list adrs` and the `adr-inventory` skill help review decisions and
their references, while `doctor --context` reports the instruction files
loaded per tool. ADR decisions now come from the status line in the body.

### Added

- **`aikata list adrs [--json]`** lists the project's ADRs with their
  status line, status class (pending / effective / superseded / retired /
  unknown / missing), the ADRs the status line names, and how many
  Markdown files refer to each
  ([ADR 0052](./docs/adr/0052-adr-inventory.md)).
- **`aikata doctor --context [--json]`** lists, for each enabled AI tool,
  the instruction files that load at session start in the current
  directory: path, bytes, and whether the file lies outside the git
  repository. Claude Code's list walks every parent directory (up to the
  root of a linked worktree) and follows `@path` imports; Codex's runs
  from the git root down. It reports files
  loaded from outside the repository with the `claudeMdExcludes` glob that
  would skip them, paragraphs repeated verbatim across the loaded files,
  and Codex input over its 32 KiB `project_doc_max_bytes` default. It
  reads files only and refuses `--fix`
  ([ADR 0051](./docs/adr/0051-effective-context-check.md)).
- **`adr-inventory` skill.** Takes stock of a repository's ADRs from that
  list, condenses the decisions that still hold, and proposes moving the
  rules `AGENTS.md` restates into `REVIEW.md` or lint. It writes nothing
  without approval and never edits an ADR's decision text.

### Changed

- **Breaking: an ADR's decision is read only from its body status line.**
  Frontmatter `status` means the document lifecycle on ADRs as on every
  other document. A decision word there now warns
  (`adr.decision-in-frontmatter`); `aikata doctor --fix` sets it to
  `stable` and, when the ADR has no status line, adds one with the old
  value. When frontmatter and the status line disagree, `doctor` reports
  `adr.status-conflict` and `--fix` leaves the file for you to settle
  ([ADR 0052](./docs/adr/0052-adr-inventory.md)).

## [0.16.0] - 2026-11-21

**`doctor` reports what needs action, and the doc map becomes opt-in.**
ADRs that declare their status in Japanese or only in frontmatter no longer
warn, duplicate ADR numbers are errors, and unreferenced GLOSSARY terms
appear only with `--verbose`. The doc map is no longer rebuilt or checked
unless `docmap.enabled: true` is set; existing map files trigger one
`doctor` warning that names the two ways forward.

### Changed

- **Breaking: the doc map is off by default.** Lifecycle commands no
  longer rebuild `.aikata/docmap.*` and `doctor` no longer checks it unless
  `.aikata/aikata.yaml` sets `docmap: {enabled: true}`. `aikata map` still
  builds it on demand. If map files exist while the map is off, `doctor`
  warns so you can enable it or delete them
  ([ADR 0050](./docs/adr/0050-doc-map-off-by-default.md)).
- **`doctor` reports duplicate ADR numbers as errors.** A shared number
  makes every "ADR NNNN" reference ambiguous. Gaps stay info
  ([ADR 0049](./docs/adr/0049-doctor-reports-what-needs-action.md)).
- `doctor` reports unreferenced GLOSSARY terms only with `--verbose`.

### Fixed

- `doctor` reads the ADR status from a `**状態**` line or the frontmatter
  `status` key, so ADRs written that way no longer warn about a missing
  `**Status**` line.

## [0.15.3] - 2026-11-21

**`sync` keeps conflicts you have not resolved yet, and doc maps stop
churning.** Re-running `sync` no longer overwrites conflict markers, and
`sync --accept-conflict <path>` records a resolution per file
([ADR 0048](./docs/adr/0048-accept-sync-conflicts-per-file.md)). Regenerating
a doc map without document changes leaves it byte-identical.

### Fixed

- `sync` preserves existing conflict markers on retry. Use
  `sync --accept-conflict <path>` to record an edited resolution per file.
- Doc maps omit unknown update dates, keep unchanged generations stable,
  and report invalid configuration. `doctor` checks enabled map views.
- `doctor` diagnoses invalid update dates and leaves stale dates for review.

### Changed

- Simplify onboarding and move released roadmap detail to the archive.
- Show what requirement needs each modeled field and distinguish design
  verification from `doctor` diagnostics in the implementation handoff.

## [0.15.2] - 2026-10-05

**Generated `CLAUDE.md` now imports `AGENTS.md`.** Claude Code does not
read `AGENTS.md` on its own when a `CLAUDE.md` exists, so the rules in the
canonical file only reached Claude when an agent chose to open it.

### Fixed

- **`aikata generate` emits `@AGENTS.md` in `CLAUDE.md`.** The generated
  wrapper used to link to `AGENTS.md` and ask the reader to read it in
  full. A link is not an import, so Claude Code sessions (and subagents)
  started without the canonical rules in context; a downstream project
  traced a run of design-rule violations to this gap. Both the `en` and
  `ja` templates now carry the import on its own line, which makes
  ADR 0002 ("`AGENTS.md` is canonical") hold for Claude as well (#161).
  Re-run `aikata generate` to pick it up. The whole of `AGENTS.md` now
  loads at session start, so a long `AGENTS.md` costs context up front.

## [0.15.1] - 2026-09-07

**Docmap no longer indexes nested git worktrees.** A scan that treated
in-tree agent checkouts as part of the document set produced
thousand-line diffs on ordinary document edits, so maintainers stopped
regenerating the map.

### Fixed

- **`aikata map` no longer indexes in-tree git worktrees.** The scan
  walked every Markdown file under the project root and skipped
  directories only by a fixed name denylist, so a nested checkout
  (a directory with its own `.git` file or directory) was catalogued
  as if it were part of the document set. In-tree agent worktrees
  therefore filled `docmap` with thousands of duplicate entries, and
  maintainers stopped regenerating it (#155). `docmeta.SkipDir` now
  prunes any nested VCS root, regardless of the directory name;
  `aikata doctor` uses the same walk. Vendor-named trees such as
  `.claude` are not skipped as a whole, so committed files under
  `.claude/skills/` stay on the map. Project-specific noise still
  goes in `docmap.exclude` (ADR 0044 D7).

## [0.15.0] - 2026-09-06

**Modeling capability + `model-feature` skill (ADR 0047).** An opt-in
per-feature design loop: `docs/usecases.md` and `docs/domain.md` give a
project a lightweight use-case ledger and domain model, and the
`model-feature` skill writes to them before implementation whenever a
change is about to alter externally observable behaviour.

### Added

- `aikata enable modeling` / `aikata init --with-modeling` scaffolds an
  opt-in document pair: `docs/usecases.md` (use-case ledger) and
  `docs/domain.md` (domain model, with per-field use-case links).
  Both join the default `aikata doctor` managed surface. (ADR 0047)
- `model-feature` first-party skill — a per-feature design loop that
  writes a use case, propagates it into the domain model, fixes new
  terms in `GLOSSARY.md`, and hands off before implementation. Fires
  only when externally observable behaviour changes; advisory, never
  gating. (ADR 0047)

### Changed

- `track-context` now hands off to `model-feature` when the work about
  to start changes externally observable behaviour.
- **Go toolchain floor raised to 1.24** — `go.mod`, the CI matrix, and the
  release workflow. macOS 26's dynamic loader rejects Mach-O binaries with
  no `LC_UUID` load command, and the Go linker only began emitting one in
  1.24; under 1.21 every externally linked test binary (anything reaching
  `net`, `crypto/x509`, or `os/user`) aborted at startup on the
  `macos-latest` runner. Installing from a release archive or via the
  install script is unaffected — those binaries are cross-compiled with
  `CGO_ENABLED=0`, link internally, and always ran. `go install` from
  source now requires Go 1.24+.

### Fixed

- **`aikata sync` now re-renders the `modeling`, `prompts`, and `env`
  documents.** `internal/sync`'s flag struct had no field for these
  three capabilities, so their files were missing from the upstream
  render: sync reported `docs/usecases.md`, `docs/domain.md`,
  `docs/prompts.md`, and `.env.example` as `upstream-removed` and
  **dropped their manifest entries**, after which aikata stopped
  tracking those documents entirely. Nothing was ever deleted or
  overwritten on disk. `modeling` ships with this fixed from the start;
  `prompts` and `env` adopters have carried the bug since those
  capabilities were added and recover on their next `aikata sync`. Note
  that a hand-edited file among the four will now classify as divergent
  rather than being ignored — preserved, not overwritten, per ADR 0025.

**Adopting into an existing repo?** `docs/domain.md` is a plausible
pre-existing filename. If you already have a hand-authored file at that
path and don't want it held to the `modeling` frontmatter contract, add
it to `doctor.exclude` in `.aikata/aikata.yaml` before enabling the
capability.

## [0.14.0] - 2026-06-12

**Structure-migration assistant: the `migrate-structure` skill (ADR 0046).**
The reconcile corner of the prescriptive / descriptive / reconcile triad:
`docs/layout.md` says where documents *should* live, the doc map (v0.13.0)
records where they *do* live, and this skill proposes moving the off-structure
difference into place — dry-run first, `git mv` only after explicit approval,
never rewriting document contents. The aikata CLI stays observation-only;
there is no `aikata migrate` verb.

### Added

- New first-party `migrate-structure` skill: reads the doc map's external
  (`managed: false`) set, maps each document to its recommended destination
  per `docs/layout.md`, presents a dry-run plan, and applies approved moves
  with `git mv`, then rebuilds the doc map. Ships across the universal /
  Claude Code (plugin + standalone) / Codex trees with a thin
  `/aikata:migrate-structure` Claude Code plugin command.
- [ADR 0046](docs/adr/0046-structure-migration-assistant-boundary.md) records
  the observe → propose → confirm-move mutation boundary, the
  observation-only CLI contract, and the skill-not-verb decision.

### Notes

- The assistant relocates documents only; it never overwrites a destination,
  deletes, or edits file contents. Broken links a move causes are surfaced by
  `aikata doctor` for a separate, reviewable follow-up (ADR 0046 D4).
- Plugin / marketplace version lockstep bumped to `0.14.0`.

## [0.13.0] - 2026-06-12

**Doc map: an always-current, machine-derived map of the document set
(ADR 0044).** Every aikata project gains `.aikata/docmap.yaml` (data
layer) and `.aikata/docmap.md` (readable view) describing its documents —
inventory, cross-references, freshness, and a managed/external split — so
an agent or human can orient from one read. Built from documents only (no
source code is read), preserving the stack-agnostic core. The classifying
model behind it is recorded in ADR 0045 (source/regenerability, not decay).

### Added

- New `aikata map` command: rebuild the document map explicitly. Catalogs
  Markdown only — no aikata config required, so it runs in any repository.
- `.aikata/docmap.yaml` (data layer / single source of the map's truth)
  and `.aikata/docmap.md` (directory tree + Mermaid `doc → doc` graph,
  degrading to a flat adjacency list past ~40 nodes, + a `path → summary`
  index). Summary extraction is best-effort and degrades gracefully
  (`summary:` frontmatter → leading blockquote → first paragraph → H1 →
  filename), so a repository adopting aikata later needs no document
  refactor to be mapped.
- Isolated doc-map rebuild as a final step of `init` / `fill` / `enable` /
  `sync` / `generate`, decoupled from per-tool provider failures and
  suppressed on `--dry-run` and `init` proposal mode.
- `aikata doctor` freshness check: an in-memory rebuild is compared to the
  on-disk map; drift or a missing map is a **warning** (never an error),
  and `aikata doctor --fix` regenerates it. Only structural drift counts —
  the `generated:` date is aligned before comparing, so the map does not
  read as stale merely because time has passed.
- Optional `docmap` config block in `.aikata/aikata.yaml`
  (`formats` / `targets` / `exclude`) and optional `json` / `txt` / `mmd`
  renderers. The data layer (`yaml`) is always written.
- New `internal/docmeta` package: the shared front-matter and link parser
  used by both `doctor` and the doc map, so link/front-matter parsing and
  the scan-skip baseline cannot drift between the two surfaces.

### Notes

- The doc map is a mandatory derived artifact under the `.aikata/` machine
  zone (like `manifest.yaml`); it is committed, not manifest-tracked, and
  not merged by `sync` — freshness is guaranteed by the doctor check
  (ADR 0044 D6). It reads documents only and builds no source-code graph.

## [0.12.0] - 2026-06-10

**Command-wrapper skill surface with capability names (ADR 0043).** The
first-party skills are renamed to capability-stating names and the Claude
Code plugin regains thin slash commands fronting them, plus a new
`refresh-docs` skill for keeping a downstream repo current with the latest
aikata. Supersedes ADR 0040 D1 (the `aikata-` prefix rule) and ADR 0041 D1
(the skills-only / no-commands surface).

### Added

- New `refresh-docs` skill (and `/aikata:refresh-docs` command): a
  downstream-maintenance loop that brings a repo's docs up to the latest
  aikata — check/upgrade the binary (`aikata update`), pull template
  changes (`aikata sync`), fill missing canonical docs (`aikata fill`),
  reconcile consistency (`aikata doctor`), retire deprecated docs by
  judgement, and regenerate tool files (`aikata generate`).
- Thin Claude Code plugin slash commands `/aikata:manage-docs` and
  `/aikata:refresh-docs`, auto-discovered from `commands/*.md`.

### Changed

- Renamed the first-party skills to capability names without the `aikata-`
  prefix: `aikata-cli` → `manage-docs`, `aikata-context` → `track-context`.
  The command namespace (`aikata:`) now carries attribution.
- Skills are now `user-invocable: false`, so in the Claude Code plugin the
  commands are the single user-facing entry and the skills do not
  double-list in the `/` menu. `track-context` stays skill-only (it fires
  by description-match and is not user-triggered).

### Notes

- The command surface is Claude Code **plugin**-only; Codex, the Claude
  Code standalone skill, and the universal install remain skill-only and
  rely on model invocation (accepted platform asymmetry, see ADR 0043).

## [0.11.1] - 2026-06-07

**Working-state slot clarification.** Tightens the generated context model
so projects understand the difference between long-term memory, short-term
working state, and design-decision anchors.

### Changed

- Clarified the generated context-slot model: `docs/memory/` is long-term
  memory, `docs/tasks/current.md` is short-lived working state rather
  than a backlog, and `docs/adr/` anchors design decisions. The default
  task slot remains a single `current.md` entry point for v0.11.1 while
  optional per-work task files remain a deferred design question.

## [0.11.0] - 2026-06-05

**New `aikata fill` verb + minimal-scope manifest fix (ADR 0042).** A
zero-config way to bring an existing repository under aikata — or top up a
managed one — by writing only the documents it is missing, never
overwriting anything.

### Added

- **`aikata fill`.** Renders the canonical document set the repository's
  scope defines and writes only the **missing** files; existing files
  (including hand-edited ones) are never overwritten, and the run is
  idempotent. Scope is inferred with no flags: from `.aikata/` when the
  project is already managed, otherwise the `standard` scope is used and
  the repo is adopted (project name = directory name). The manifest is
  recorded from the upstream rendering, so a hand-edited file is preserved
  as `user-only-edit` on the next `aikata sync`. Managed-append files
  (`.gitignore`) get the aikata block merged in place, identical to
  `aikata init`. Resolves Q-INTEROP-03; the broader CLAUDE.md-parsing
  `adopt` idea is dropped. See
  [ADR 0042](./docs/adr/0042-fill-command-for-canonical-document-completion.md).

### Fixed

- **`--scope minimal` no longer writes an unusable manifest.** Minimal is
  config-lite (ADR 0024): it shipped `.aikata/manifest.yaml` but no
  `aikata.yaml`, so no command could ever consume that manifest
  (`sync`/`enable`/`new` all require the config). The manifest is now kept
  in lockstep with `aikata.yaml` — minimal projects create no `.aikata/`
  directory. `doctor` reads the manifest opportunistically and falls back
  cleanly, so this is behaviour-preserving there.
- **Clearer `aikata sync` error when config is absent.** Running `sync` in
  an unmanaged directory (or a minimal-scope project) now returns an
  actionable message pointing at `aikata fill` / `--scope standard`
  instead of the raw "file does not exist".

## [0.10.3] - 2026-06-03

**Skills-only surface + fixed Claude Code skill discovery (ADR 0041).** The
two skills now load and are `/`-invocable in Claude Code for the first time,
and the surface is uniform across Claude Code, Codex, and universal.

### Fixed

- **`aikata-cli` / `aikata-context` now load in Claude Code.** Plugin skills
  must be `skills/<name>/SKILL.md` *directories* (auto-discovered); the
  v0.10.0–v0.10.2 plugin shipped them as flat `skills/<name>.md` files under a
  non-standard `components` manifest object, so Claude Code silently dropped
  them while only the `commands/*.md` loaded. Both the plugin and the
  standalone `~/.claude/skills/` copies are migrated to the directory layout,
  and the manifest moves to the required `.claude-plugin/plugin.json`
  (`claude plugin validate` passes). Skills are invoked namespaced as
  `/aikata:aikata-cli` and `/aikata:aikata-context`.
- **Stale plugin install docs.** `dist/claude-code/plugin/README.md` pointed at
  a never-shipped `aikata-plugin.tar.gz` with a leftover v0.6 TODO; replaced
  with the marketplace install.
- **Docs: universal skill update command.** The universal-skill update note
  said to re-run `npx skills add`; the documented mechanism is the dedicated
  `npx skills update` command.

### Removed

- **The six Claude Code slash commands** (`/aikata-init`, `/aikata-generate`,
  `/aikata-doctor`, `/aikata-sync`, `/aikata-new`, `/aikata-enable`) are
  removed (ADR 0041). They duplicated the `aikata-cli` skill's domain and had
  no Codex equivalent; the surface is now the two skills only, uniform across
  platforms. The Claude Code plugin manifest is reduced to standard metadata
  (skills auto-discover; the `components` and `requires` objects are dropped).

### Changed

- Codex plugin `description` aligned with the Claude Code wording
  ("… projects (AGENTS.md, CLAUDE.md, ADRs) via the aikata CLI").
- Version lockstep bumped to **0.10.3**.

## [0.10.2] - 2026-06-02

**Docs: update-friendly (non-pinned) install defaults + consistent README
coverage.** No code change — both marketplace manifests already use
local-path sources; the `--ref` pin lived only in the example commands.

### Changed

- **Codex install is non-pinned by default.** The documented primary
  command drops `--ref` (`codex plugin marketplace add shigindo-inc/aikata`),
  so it tracks the default branch and stays current. The update path is
  `codex plugin marketplace upgrade aikata && codex plugin add aikata@aikata`.
  Pinning a tag (`--ref vX.Y.Z`) is documented as an optional
  reproducibility choice, with the caveat that a pinned marketplace cannot
  be advanced by `upgrade` — it must be removed and re-added. This avoids
  the failure mode where re-running `marketplace add --ref <new>` over an
  already-added marketplace errors and silently leaves a stale plugin
  installed.
- **README consolidates agent skill/plugin install into one
  `Agent skills & plugins` subsection** covering all three surfaces
  (Claude Code, Codex, universal `npx skills`) consistently, with the
  per-surface depth deferred to `dist/README.md` as the single source of
  truth. Adds the previously-missing universal `npx skills` surface and
  removes the README↔dist/README command duplication.
- **`dist/README.md`** documents the Codex update path and the
  remove-and-re-add recovery for an old/pinned marketplace, and notes that
  the universal `tree/main` install is updated by re-running `npx skills add`.
- Version lockstep bumped to **0.10.2**.

## [0.10.1] - 2026-06-02

**Fix: `aikata-context` skill frontmatter was unparseable YAML.** The
v0.10.0 `aikata-context` `description` contained an unquoted `: `
(colon-space), which the agent-skill ecosystem and Claude Code / Codex
parse as a YAML mapping — so the skill failed to load on every platform
(`npx skills add` reported "Found 1 skill", omitting `aikata-context`).
`aikata doctor` excludes `dist/`, so the existing checks did not catch it.

### Fixed

- **`aikata-context` `description` no longer breaks YAML** — the
  colon-space is replaced with an em-dash and the slot list is
  comma-separated. The skill now loads on all platforms.
- **Universal install command corrected** — point `npx skills add` at the
  `dist/universal-skill` **container** (it walks one level deep and
  discovers both skills); a per-skill subdirectory path finds nothing.
  `dist/README.md` and `README.md` updated, plus a Claude Code / Codex
  plugin-update path in the reinstall section.

### Added

- **`TestSkillFrontmatterParsesAsYAML`** — every first-party SKILL.md
  frontmatter must parse as a YAML mapping with a non-empty `name` and
  `description`, closing the gap that let malformed frontmatter ship
  (`dist/` is outside `doctor`'s scope).

### Changed

- Version lockstep bumped to **0.10.1**.

## [0.10.0] - 2026-06-02

**Collaboration-operation skills (ADR 0040).** The single first-party
`aikata` skill is split by responsibility into two small, composable
skills shipped from the same marketplace entry and plugin: `aikata-cli`
(when and how to invoke the CLI) and `aikata-context` (the daily in-repo
context-maintenance loop). No runtime agent, MCP server, or app
integration is introduced; the skills remain guidance the user's existing
agent reads.

### Added

- **`aikata-context` skill** — triggers when an agent begins non-trivial
  work in an aikata-managed repository (recognizable by `AGENTS.md` /
  `.aikata/aikata.yaml`). It teaches the context-maintenance loop: read
  the relevant canonical documents before editing; keep
  `docs/tasks/current.md` current at start / progress / completion when
  the slot exists; classify durable information into the correct slot
  (invariant rules → `AGENTS.md`, requirements → `SPEC.md`, design
  decisions → `docs/adr/`, durable facts/preferences → `docs/memory/`,
  in-flight state → `docs/tasks/current.md`); and check documentation
  impact, verification results, unresolved questions, and handoff state
  before declaring work complete. It delegates command execution to
  `aikata-cli`.

### Changed

- **The CLI-wrapper skill is renamed `aikata-cli`** (was `aikata`), with
  unchanged scope: `init`, `enable`, `new`, `generate`, `doctor`, `sync`,
  generated-artifact safety, and `doctor --json` (schema v1) parsing.
- **Single canonical skill content; copies for discovery only** (ADR
  0040). `dist/universal-skill/<skill>/SKILL.md` is the single source of
  each skill's content; the Codex plugin, Claude Code plugin, and Claude
  Code standalone copies are byte-identical to it. The prior
  universal-vs-Claude-Code content divergence is retired.
- **Distribution layout** moves to a per-skill directory tree across the
  universal, Codex, and Claude Code distributions. The Claude Code plugin
  manifest lists both skill files; the Codex plugin auto-discovers both.
  Version lockstep is bumped to 0.10.0 across the marketplace and plugin
  manifests.

### Removed

- **The single-file `.md` release assets** (`aikata-skill.md`,
  `aikata-universal-skill.md`) are dropped — a single file can no longer
  represent the two-skill surface. The universal and Codex tarballs plus
  the self-hosted marketplaces are the install path. No backward-compat
  aliases or transitional packaging are retained; see `dist/README.md`
  for the reinstall step.

## [0.9.8] - 2026-06-02

**`.gitignore` managed-block unification (ADR 0038) + documentation
hygiene (ADR 0039).** Internal hardening: one coherent representation for
`.gitignore` across `init` and `sync` so the file can never grow conflict
markers, plus a recorded per-file-class doc-hygiene policy and a leaner
first-read context surface. Closes the open Q-INTEROP-04 sub-questions.

### Changed

- **`aikata sync` routes `.gitignore` through the managed block** (ADR
  0038), not the generic 3-way merge. Only the aikata-owned
  `# >>> aikata managed >>>` block is refreshed; user lines outside the
  markers are byte-preserved and a `.gitignore` sync can never produce
  git-style conflict markers. A fresh `aikata init` now also writes the
  framed block, so init and sync share one on-disk representation. A
  pre-0.9.8 markerless `.gitignore` is migrated in place on first sync
  (no duplicated block). Resolves Q-INTEROP-04 (a); the (b) decision —
  never managed-append into prose — is enforced by a guard test.
- **Documentation hygiene pass** (ADR 0039). Removed eight fully-resolved
  open-questions whose record lives in an ADR (Q-DESIGN-04/-09/-12/-13,
  Q-ECOSYSTEM-03, Q-DOCTOR-01, Q-INTEROP-04, Q-INTEROP-05), taking
  `open-questions.md` from 476 to 340 lines. Moved the released Phase 1 –
  v0.8.5 ROADMAP checklists to `docs/roadmap-archive.md` behind a summary
  table (`ROADMAP.md` 1443 → 545 lines). Condensed the shipped
  v0.9-core-concept-stabilization design note to an Outcome pointer.

### Added

- **ADR 0038** — Unify `.gitignore` on the managed block across init and
  sync. **ADR 0039** — Documentation hygiene & context budget (the
  per-file-class rubric, linked from `CONTRIBUTING.md`).
- **`ARCHITECTURE.md` §3.4 "File write disciplines"** — a single
  reference table classifying the seven per-file write disciplines
  (overwrite / atomic full-tree / managed-append / create-or-skip /
  refuse-on-collision / proposal-fallback / 3-way-merge) and the two
  cross-cutting modifiers (`sync.own`, manifest tracking), previously
  documented only piecemeal across ADRs and code. Write discipline #3
  (managed-append) now governs both `init` and `sync` (ADR 0038).
- **`docs/roadmap-archive.md`** — the released Phase 1 – v0.8.5 roadmap
  detail, preserved verbatim with links rewritten for the new location.

## [0.9.7] - 2026-06-02

**Adoption mutation boundaries (ADR 0037).** Tightens four ways aikata
reached beyond the shared-context document surface it can safely own,
surfaced by adopting aikata into an existing Agent Skills repository
where `doctor --fix` added aikata frontmatter to third-party `skills/**`
files and project-owned `CONTRIBUTING.md`.

### Changed

- **`aikata doctor` defaults to the managed document surface** (ADR 0033
  / ADR 0037 D1). The `frontmatter` / `updated` / `glossary` checks now
  validate only the canonical docs, the known aikata-owned `docs/`
  subtrees, and any manifest-tracked Markdown — not arbitrary repository
  Markdown. Third-party files (`skills/**`, vendored docs, project-owned
  prose) are left alone unless explicitly included. `doctor.exclude`
  (ADR 0021) remains additive; `doctor --fix` uses the report's scope.
- **Scaffolded `.gitignore` managed block shrunk to aikata-owned
  residue** (ADR 0037 D2). It now carries only `/.aikata-proposed/`, the
  generated AI-tool artifact paths, and a minimal **always-on** secret
  baseline (`.env`, `.env.local`). Flutter / TypeScript build rules,
  editor / OS rules, coverage rules, the broad `*.local` pattern, and the
  stale `docs.generate_gitignore: false` comment are removed — stack and
  editor ignore policy belongs to the downstream project. The secret
  baseline is unconditional (not tied to the env capability): aikata
  already preaches "never commit secrets," and a `.env` ignore for an
  absent file costs nothing while a missing one can leak credentials.
- **`.env.example` is no longer a default-scope scaffold file**
  (ADR 0037 D3). The example file moves behind the opt-in `env`
  capability (see Added); the `.env` secret ignore above stays
  unconditional. Canonical `AGENTS.md` / `README.md` templates mention
  `.env.example` as an inline pattern instead of hard-linking it, so the
  reference never dangles. Removal from existing projects is sync-visible
  but non-destructive (ADR 0019).
- **`aikata init` in a non-empty directory without `--force` no longer
  errors** (ADR 0037 D4). It renders the full scaffold under
  `.aikata-proposed/` and exits 0 with an actionable notice, matching the
  long-documented adoption fallback. A populated `.aikata-proposed/` is
  refused (`ErrProposalExists`) rather than overwritten.

### Added

- **`aikata enable env` / `aikata init --with-env`** — opt-in capability
  that scaffolds the `.env.example` template. Mirrors the v0.9.2
  reusable-prompts capability: schema-v2 `components.env`,
  manifest-tracked, `sync`-preserved (ADR 0037 D3). (The `.env` secret
  ignore is unconditional, independent of this capability.)
- **`aikata doctor --all-markdown`** — broad-audit mode that restores the
  whole-repository Markdown walk for projects that want it. aikata's own
  CI gate uses `--all-markdown --strict` (ADR 0037 D1).

### Migration

- Projects scaffolded before v0.9.7 keep their existing `.gitignore`
  lines; the smaller managed block is applied the next time the
  aikata-owned block is refreshed (`aikata init --force`). Nothing is
  removed automatically.
- A project that wants the previous broad `aikata doctor` behavior on a
  CI gate adds `--all-markdown`.

## [0.9.6] - 2026-06-01

**Codex native distribution (ADR 0036).** Advances the Codex skill-only
native wrapper from ADR 0015's v1.0 deferral now that the platform shape
needed by aikata is stable. Codex gains a native install path and App
skill-card metadata around the same thin CLI wrapper already shipped as
the universal skill. No Go CLI behaviour change.

### Added

- **Codex native distribution (ADR 0036)** — `dist/universal-skill/`
  now includes Codex App metadata under `agents/openai.yaml`, and
  `dist/codex/plugin/` packages the same skill as a first-party Codex
  plugin. The root `.agents/plugins/marketplace.json` exposes the plugin
  through Codex's self-hosted marketplace flow.
- **Agent distribution archive assets** —
  `aikata-universal-skill.tar.gz` and `aikata-codex-plugin.tar.gz` are
  generated before GoReleaser runs. CI smoke-checks their required
  entries while preserving the existing `aikata-universal-skill.md`
  release asset.

### Changed

- Release metadata lockstep now covers the Claude Code plugin,
  Claude Code marketplace, and Codex plugin manifest.

## [0.9.5] - 2026-06-01

**Plugin command surface + marketplace version lockstep.** Rounds out the
Claude Code plugin and pins the distribution-metadata versioning policy.

### Added

- **`/aikata-new` and `/aikata-enable` plugin slash commands** — the
  Claude Code plugin previously exposed only the init / sync / doctor /
  generate lifecycle loop; it now also surfaces aikata's authoring-growth
  verbs. `/aikata-new` wraps `aikata new <artifact>` (ADR creation,
  app-icon, mascot); `/aikata-enable` wraps `aikata enable <capability>`
  (ui / api / tdd / changelog / prompts / memory / monorepo / stack /
  ai-tool / workflow). Both pass `$ARGUMENTS` through to the CLI.
- Both first-party skills (`dist/claude-code/skill/SKILL.md` and
  `dist/universal-skill/SKILL.md`) now document `aikata enable` /
  `aikata new`, which they previously omitted.

### Changed

- **`plugin.json` / `marketplace.json` versions now bump in lockstep with
  every release** (documented in CONTRIBUTING § Release flow and
  ARCHITECTURE §6.5). Both are set to `0.9.5`, resolving the v0.9.4 gap
  where the marketplace still advertised `0.9.3` (v0.9.2 / v0.9.4 shipped
  no plugin change, so the version had been frozen). Note: an
  already-installed marketplace plugin does not auto-update; re-add or
  update the marketplace to pick up the new version.

## [0.9.4] - 2026-06-01

**Native self-update.** `aikata update --apply` for the channels that
exist today (ADR 0032 D2, [ADR 0035](./docs/adr/0035-native-self-update-safety.md)).
Numeric order is direction, not ship order (ADR 0032 D4).

### Added

- **`aikata update --apply`** — native self-update routed by install
  channel (`internal/install.Detect()`):
  - `install-script` / `github-release` perform an in-place **binary
    swap**: download the host release archive, **verify its SHA-256
    against `checksums.txt` before extracting** (verify-before-swap), then
    atomically replace the running binary (`os.Rename`; POSIX-safe).
  - `go-install` is shown the channel-native `go install …@latest`.
  - `homebrew` / `npm` print an actionable "use your package manager"
    stub (real channels deferred to v0.9.9).
  - Windows and unknown installs get manual-download guidance (a running
    `.exe` cannot be replaced in place); permission-denied paths get an
    actionable re-run/reinstall message.

### Security

- Self-update modifies the running binary, so its trust model is recorded
  for review (ADR 0035, `SECURITY.md` Agent Safety): SHA-256 against
  `checksums.txt` over HTTPS-to-github as the transport anchor; cosign
  verification is a documented non-goal for v0.9.4. A tampered-archive
  regression test asserts a checksum mismatch errors **and leaves the
  target binary unchanged**.

## [0.9.2] - 2026-06-01

**Scope discipline.** Two changes that keep the default `standard`
scaffold lean (ADR 0028 core-concept stabilization): add opt-in
brand-exploration artifacts, and move the empty reusable-prompt library
off the default surface. Also closes the v0.9.0 core-concept
stabilization tail (numeric order is direction, not ship order: v0.9.2
ships after v0.9.3 — ADR 0032 D4).

### Added

- **Brand-exploration artifacts (ADR 0031)** — `aikata new app-icon` and
  `aikata new mascot` stamp `docs/design/app-icon-concepts.md` and
  `docs/design/mascot-character-ideas.md` with concise bilingual starter
  structures (external-LLM product context, constraints, candidate
  comparison, self-contained image-generation prompts + negative prompts,
  selection follow-up). One-off artifacts: not recorded in
  `.aikata/manifest.yaml`, not restored by `aikata sync`, and refusing to
  clobber an existing file. Listed under `aikata list artifacts`. Not
  emitted by any default scope, `--with-ui`, or stack selection.
- **Reusable-prompt library opt-in (ADR 0034)** — `aikata enable prompts`
  and `aikata init --with-prompts` (with a matching interactive question)
  render `docs/prompts.md` as a single-file capability with the schema-v2
  `components.prompts` flag, manifest tracking, and `sync` preservation.

### Changed

- **`docs/prompts.md` removed from the default `standard` / `flutter` /
  `typescript` scopes** (ADR 0034, Q-DESIGN-12) — the empty
  reusable-prompt skeleton no longer ships by default; it is now opt-in
  (see Added). **Migration**: this is sync-visible but non-destructive
  (ADR 0019) — an existing project keeps its `docs/prompts.md`; on the
  next `aikata sync` the file is treated as user-owned (it simply stops
  receiving upstream updates). Run `aikata enable prompts` to track it as
  a managed capability again, or delete it and the deletion will stick.

### Decided (documentation-only)

- **`doctor` default-scope direction (ADR 0033)** — `aikata doctor`'s
  default walk should validate primarily the aikata-managed document
  surface, with an explicit broader audit mode and `doctor.exclude`
  retained as an escape hatch. The behavior change is deliberately
  deferred to its own scoped step with before/after coverage proof (no
  `doctor` behavior change in this release). Resolves Q-DOCTOR-02
  (direction only).
- **v0.9.0 core-concept stabilization tail closed** — external stack
  repositories, third-party skill management, new workflow domains, and
  broad native-wrapper proliferation are confirmed off the critical path
  (demand-driven). ROADMAP / open-questions hygiene.

## [0.9.3] - 2026-05-31

First of the three value-ordered channel-publication lines
([ADR 0032](./docs/adr/0032-split-channel-publication-by-distribution-value.md)
D1): **agent-ecosystem distribution**. Ships the distribution surface
that matches aikata's core identity — agent-facing shared-context tooling
discoverable where its users already work (ADR 0028). These are additive
`dist/` artifacts; `minimal` / `standard` CLI output is unchanged
(Do-No-Harm).

### Added

- **Universal `npx skills` package** — new tool-agnostic skill at
  `dist/universal-skill/SKILL.md` per
  [ADR 0015](./docs/adr/0015-first-party-skill-plugin-distribution.md).
  It teaches any `AGENTS.md`-reading agent how to invoke the aikata CLI
  and installs into the universal `.agents/skills/` layout via
  `npx skills add …/tree/main/dist/universal-skill --agent universal`.
  `dist/universal-skill/` is the canonical source — no publication mirror
  repository is required. The skill is also attached as the
  `aikata-universal-skill.md` release asset.
- **Claude Code marketplace readiness** — a root
  `.claude-plugin/marketplace.json` lists the v0.6.0 plugin scaffold so
  the repository is installable as a self-hosted marketplace
  (`/plugin marketplace add shigindo-inc/aikata`). `plugin.json` is
  finalized for listing (version `0.6.0` → `0.9.3`, added `category` /
  `keywords`). The **submission act to Anthropic's canonical marketplace
  stays gated** on the upstream review flow (ADR 0032 D1); the
  self-hosted and manual-copy install paths are supported today.
- **Channel-publication split by distribution value (ADR 0032)** — split
  the former single v0.9.9 channel-publication line into three
  value-ordered lines: **v0.9.3** ships the prioritized agent-ecosystem
  distribution (universal `npx skills add` package under
  `dist/universal-skill/` plus Claude Code marketplace readiness);
  **v0.9.4** ships native `aikata update --apply` self-update for the
  channels that already exist (install-script / go-install /
  github-release); **v0.9.9** keeps the convenience-only Homebrew tap and
  npm wrapper (and the brew / npm self-update branches), deferred because
  `curl … | sh` and `go install` already cover the install gap. ROADMAP,
  the distribution-surface cadence table, the README ADR index, and
  `open-questions.md` (Q-ECOSYSTEM-04) are aligned; refines the v0.9.x
  line defined in ADR 0022.

## [0.9.1] - 2026-05-31

Second increment of the v0.9.0 core-concept stabilization line. Converges
aikata's own live documentation with the shipped surface (design note
work package A) and completes the subtractive half of Q-DESIGN-13
([ADR 0030](./docs/adr/0030-trim-stack-briefs-to-standard-guardrails.md),
which amends ADR 0029 D3).

### Changed

- **Stack briefs trimmed to standard-aligned guardrails (ADR 0030)** —
  the Flutter / TypeScript briefs (en + ja) drop over-strict mandates and
  preference-colored policy (commit-every-generated-file, a test per
  reusable widget, `prefer late over ?`, `prefer readonly`, granular
  tsconfig pins) via a standard-vs-preference test. Official standards
  (accessibility, error handling, `dart format`, `strict: true`) are kept
  and condensed. Completes the subtractive half of Q-DESIGN-13;
  `minimal` / `standard` output is unchanged (Do-No-Harm).
- **Live documentation converged with the v0.9.0 surface** — README
  status label (v0.2 → v0.9.0) and ADR index (now 0020–0030); SPEC §4.2
  describes `enable` / `new` instead of the removed `aikata add`;
  ROADMAP marks v0.8.2 / v0.8.3 released; the removed
  `docs.generate_gitignore` flag is dropped from `adoption.md` and the
  dogfood config in favour of `sync.own` (ADR 0025).

### Added

- **repolint: README ADR-index coverage check** — a test-only guard
  (not in the binary) fails CI when a numbered ADR under `docs/adr/` is
  not linked from the README, preventing the index drift from recurring.

## [0.9.0] - 2026-05-31

First increment of the v0.9.0 core-concept stabilization line
([ADR 0028](./docs/adr/0028-prioritize-core-concept-stabilization.md)).
It sharpens the stack-brief surface without widening it: stack guidance
stays document-centered and code-free
([ADR 0029](./docs/adr/0029-stack-brief-layout-convention.md)).

### Added

- **Canonical layout convention in stack briefs (ADR 0029)** — the
  Flutter and TypeScript stack briefs (`docs/stacks/<stack>.md`, en + ja)
  gain a "Project layout — where things live" section that names a
  recommended home for the theme, design tokens, and constants, plus the
  recurring AI-collaboration failure mode it prevents (literals
  scattered across widgets / modules). It is guidance, not a mandate, and
  aikata generates no code — the agent scaffolds on demand from the
  documented convention. `minimal` / `standard` output is unchanged
  (Do-No-Harm). Partially resolves Q-DESIGN-13; the subtractive
  brief-trimming half is deferred to a later evidence-led increment.

## [0.8.5] - 2026-05-31

Projects the verification discipline aikata practices on itself into the
templates it generates, without imposing a test-first methodology
([ADR 0027](./docs/adr/0027-verification-expectation-in-generated-templates.md)).
A pre-v1.0 stable-surface refinement in the 0.8.x number space.

### Added

- **Verification expectation in the standard template (ADR 0027)** — the
  standard preset `AGENTS.md` now ships a methodology-neutral hard rule:
  *"Verify before declaring done. If the project has tests or a build,
  run them and show the output before claiming a change is complete."*
  The rule is conditional, so it stays inert in a test-less project. The
  `flutter` / `typescript` presets are unchanged (they already carry a
  stack-specific verification line); `minimal` stays lean. Test-first
  remains opt-in (ADR 0003).
- **Release-flow navigation** — the repo's own `AGENTS.md` gains a
  "Cut a release" row pointing at the documented ritual in
  `CONTRIBUTING.md` and `ARCHITECTURE.md` §6.5.

### Changed

- **`docs/testing.md` template (opt-in TDD component)** — strengthened
  from a bare TODO skeleton with a "Why this matters for AI collaboration"
  rationale and a clearly-marked opt-in test-first recommendation, in
  both `en` and `ja`. Only affects projects that enable `--with-tdd` /
  `aikata enable tdd`.

## [0.8.4] - 2026-05-31

Adds opt-in workflow guides — a durable, project-local place for humans
and agents to read collaboration workflow policy without bloating
`AGENTS.md` ([ADR 0026](./docs/adr/0026-workflow-guides-as-opt-in-collaboration-docs.md)).
Git is the first built-in workflow domain.

### Added

- **`aikata enable workflow git`** — generates `docs/workflows/git.md`
  with a portable Git policy (GitHub Flow, Conventional Commits, small
  PRs, squash merges, SemVer tags, CI gates) and adds a short conditional
  pointer from `AGENTS.md`. The built-in guide ships no personal account
  names, vault paths, private helper commands, or paid-plan assumptions.
- **`workflows:` config axis** — enabled workflow guides persist as a
  list in `.aikata/aikata.yaml` (e.g. `workflows: [git]`), an orthogonal
  axis alongside `stacks:` and `ai_tools:`.

## [0.8.3] - 2026-05-30

`aikata sync` now durably preserves files a user has intentionally
rewritten, instead of oscillating between preserving and silently
overwriting them. Motivated by a downstream dogfooding report (`itteco`,
Flutter, aikata v0.8.1); [ADR 0025](./docs/adr/0025-sync-divergent-file-preservation.md)
records the decisions. Like v0.8.2, a pre-v1.0 stable-surface correction
interleaved into the 0.8.x number space.

### Fixed

- **Sync data loss (re-baseline oscillation), ADR 0025 D1** — on a
  conflict-free run the manifest is regenerated from the in-memory
  **upstream rendering**, not from a re-read of the post-merge on-disk
  bytes. Previously a `user-only-edit` file recorded the user's bytes as
  the new ancestor, so the *next* sync reclassified it as
  `upstream-applied` and silently overwrote the user's content. The
  ancestor now stays at the upstream rendering, so the edit survives
  unlimited syncs. This unifies the post-clean-run path with the
  existing `--rebaseline` ancestor principle (ADR 0011).
- **`user-deleted` resurrection (D1 side effect)** — recording the
  upstream rendering keeps the manifest entry for a deleted path, so a
  respected deletion is no longer silently re-created on the next sync
  (ADR 0019).

### Added

- **Per-file `owned` opt-out (`sync.own`), ADR 0025 D2** — an optional
  `sync.own:` glob list in `.aikata/aikata.yaml` (same matcher and
  additive semantics as `doctor.exclude`, ADR 0021; no schema bump).
  Matching paths report the new `owned` status and are never
  rendered-compared, conflict-markered, overwritten, or manifest-tracked.
  Replaces the manual `git restore` workaround for fully forked files.
- **`aikata sync --reseed`, ADR 0025 D4** — re-anchors an existing
  manifest to the current upstream rendering and exits (manifest-only
  write; no source files touched). `--rebaseline` against a project that
  already has a manifest now emits a notice pointing at `--reseed`
  instead of silently running a normal merge.

### Removed

- **Inert `docs.generate_gitignore` flag, ADR 0025 D3** — the field was
  defined, defaulted to `true`, and never read, so removal is a
  behavioural no-op. `.gitignore` stays managed by the ADR 0018
  managed-append writer; a project that wants sync to leave it alone
  lists it under `sync.own`. Old configs carrying the key still parse
  (the unknown key is ignored).

### Internal

- Extracted the shared slash-path glob matcher into `internal/glob`;
  `internal/doctor` now delegates to it so `doctor.exclude` and
  `sync.own` apply identical matching.
- The manifest schema stays at `v1` while `aikata.yaml` is `v2`: the two
  version independently by design (machine-owned regenerated record vs
  user-owned migrated document). Documented in ADR 0025; no code change.

## [0.8.2] - 2026-05-30

CLI surface correction: `aikata init`'s fused `--preset` enum is split
into the orthogonal `--scope` (documentation breadth) and `--stack`
(target technology) axes, alongside the existing `--lang` (ADR 0024).
A pre-v1.0 stable-surface change interleaved into the 0.8.x number space
(not part of the v0.8.0 / v0.8.1 security theme). Ships the final flag
*shape* and the `--preset` deprecation window; it does **not** add new
buildable `scope × stack` combinations — the four preset template trees
are independently authored, so unlocking new combinations needs a
deferred template refactor (ADR 0024 Scope boundary).

### Added

- **`--scope` flag** — documentation scope (`minimal | standard`;
  default `standard`). `extended` stays reserved (ADR 0017).
- **`--stack` flag** — target stack, multi-valued in syntax (repeatable
  / comma-separated; `flutter | typescript`). Empty = stack-agnostic.
  Writes the existing `aikata.yaml` `stacks:` list directly (no schema
  bump). v0.8.2 accepts a single stack paired with `--scope standard`.
- Interactive `aikata init` now asks **scope** then **stack** (never
  "preset").

### Changed

- **`--preset` is now a deprecated alias** for `--scope` / `--stack`
  (removed in v1.0): `minimal`/`standard` → `--scope`,
  `flutter`/`typescript` → `--scope standard --stack <name>`. Using it
  prints a one-line deprecation notice to stderr; combining it with
  `--scope`/`--stack` is an error. Existing `--preset` invocations keep
  producing byte-identical output.
- `(scope, stack)` resolves only to the four combinations that have a
  template tree (`minimal`, `standard`, `standard+flutter`,
  `standard+typescript`); `minimal`+stack, multi-stack, and `extended`
  return an explicit "not yet supported" error instead of a half-wired
  fallback.
- GLOSSARY gains `scope` / `stack` terms and reframes `preset` as the
  deprecated alias; README / SPEC / ARCHITECTURE / `docs/` examples use
  the `--scope` / `--stack` vocabulary.

### Removed

- Internal `stacksForPreset` helper — the CLI now resolves the
  `(scope, stacks)` axes to a template tree directly.

## [0.8.1] - 2026-05-29

Supply-chain hardening of the release pipeline (ADR 0023). No change to
the binary or generated templates. Validated end-to-end via a
`v0.8.1-rc` prerelease: keyless signing produces
`checksums.txt.sigstore.json` and `cosign verify-blob --bundle` returns
`Verified OK`.

### Added

- **Supply-chain signing** (v0.8.1, ADR 0023) — release-pipeline
  hardening. No change to the binary or generated templates.
  - Keyless **cosign** signing of `checksums.txt` via GitHub OIDC
    (`id-token: write` in `release.yml`). The release now also carries
    `checksums.txt.sigstore.json` (the cosign v3 Sigstore bundle, cert +
    signature combined); verifying the checksum file transitively
    authenticates every archive.
  - **SBOM** per archive (SPDX, generated by syft via GoReleaser
    `sboms:`), uploaded as a release asset.
  - All third-party GitHub Actions in `ci.yml` / `release.yml` pinned to
    full commit SHAs (Dependabot keeps them current). A new
    `goreleaser-check` CI job validates `.goreleaser.yml` on every PR.
  - README "Verifying a release signature" section and a
    `scripts/install.sh` note document `cosign verify-blob`. The
    installer remains dependency-free; `sha256sum -c` still suffices for
    integrity.

## [0.8.0] - 2026-05-29

Security & governance hardening of the aikata repository itself
(ADR 0022), ahead of the v0.9.x channel-publication line. All changes
are repo-meta or test-only; the binary and generated templates are
unchanged. Supply-chain signing (cosign + SBOM + SHA-pinned Actions) is
the separate v0.8.1 line.

### Added

- **Security & governance hardening** (v0.8.0, ADR 0022) — brings the
  aikata repository itself up to the governance bar for a published OSS
  project. No change to the binary or generated templates.
  - `SECURITY.md` — private disclosure via GitHub Security Advisories,
    secret-handling expectations, and an **Agent Safety** section.
  - `.github/CODEOWNERS` — maintainer review required on the sensitive
    surface (`/.github/`, `/AGENTS.md`, `/SECURITY.md`,
    `/.goreleaser.yml`, `/ROADMAP.md`, `/docs/adr/`).
  - Secret / privacy scan gate — a Go test in `internal/repolint`
    (test-only, not in the binary) runs under the existing
    `go test ./...` CI matrix. It rejects tracked `.env` / `*.local*`
    files and scans tracked content for PEM private-key headers,
    credential assignments, local user paths, and private emails.
    Patterns require the shape of a real leak so the repo's own docs do
    not self-trip, and a self-test proves no pattern is silently dead.
  - `.github/dependabot.yml` — weekly `github-actions` and `gomod`
    checks.
  - `CONTRIBUTING.md` — explicit "no direct pushes to `main`" rule and
    an Agent Contributions section cross-referencing SECURITY.md.

### Changed

- `.gitignore` now also ignores `*.local.yaml` and `*.local.yml`
  (alongside the existing `.env`, `.env.local`, `*.local`). The
  committed `.aikata/aikata.yaml` does not match these, so dogfooding is
  unaffected.

## [0.7.4] - 2026-05-29

Pre-v1 cleanup patch that retires the legacy `.ai/aikata.yaml`
compatibility layer introduced before v0.3.2. The stable surface now
has a single config location: `.aikata/aikata.yaml`. ADR 0020 records
the decision.

### Removed

- The `.ai/aikata.yaml` compatibility layer. The runtime now accepts
  only `.aikata/aikata.yaml`; `aikata generate` no longer auto-migrates
  `.ai/`, and `aikata doctor --fix` no longer emits or repairs
  `config.legacy-path`. Projects still on `.ai/aikata.yaml` must move
  the file to `.aikata/aikata.yaml` manually (a one-time `git mv`).
  ADR 0020 documents the cleanup.

## [0.7.3] - 2026-05-29

Patch release that lets `aikata doctor` step out of the way for
subtrees that follow a different markdown frontmatter contract —
in particular Claude Code plugin layouts at
`plugins/<name>/skills/<name>/SKILL.md`. A new optional
`doctor.exclude:` glob list in `.aikata/aikata.yaml` filters paths
at the markdown-walk layer, so `checkFrontmatter`, `checkUpdated`,
and `checkGlossary` all honour the exclusion uniformly (ADR 0021).

### Added

- **Configurable doctor exclusion** (ADR 0021): a new optional
  top-level `doctor:` block in `.aikata/aikata.yaml` accepts an
  `exclude:` list of glob patterns. Matching paths are skipped at
  the markdown-walk layer so `checkFrontmatter`, `checkUpdated`,
  and `checkGlossary` all honour the exclusion consistently. The
  hardcoded `skippedDirs` / `skippedFiles` baselines remain in
  place; user-supplied excludes are additive. aikata ships zero
  default exclusions — the ADR documents recommended snippets for
  Claude Code plugin layouts (`plugins/**`,
  `**/.claude-plugin/**`, `**/SKILL.md`).
- `internal/doctor/glob.go` — small in-tree matcher supporting
  `*` (single segment), `**` (recursive), and literals. No new
  external dependency; doublestar / filepath.Match are recorded as
  Alternatives Considered in ADR 0021.

### Changed

- `internal/doctor.Options` gains an `Excludes []string` field
  (zero-value `nil` preserves pre-v0.7.3 behaviour).
- `internal/cli/doctor.go` reads `.aikata/aikata.yaml` via
  `config.Load` (non-mutating) before each `doctor.Run` invocation
  and threads `Doctor.Exclude` into `Options.Excludes`. Missing or
  unreadable config falls back to an empty list so non-init'd
  trees keep running through doctor unchanged.

## [0.7.2] - 2026-05-29

Closes the v0.7.x line. Three loosely-coupled items shipped
together: an idempotent managed-block append writer for
`.gitignore` (ADR 0018), an explicit no-silent-delete contract for
`aikata sync` (ADR 0019), and an existing-repo adoption guide
(`docs/adoption.md`). `aikata init --force` against a repository
with a hand-written `.gitignore` now merges the aikata-owned block
in place instead of overwriting user-owned entries. v0.7.x is
considered closed at v0.7.2 unless a critical patch is needed; the
next planned line is v0.8.x (channel publication).

### Added

- **Managed-block append writer for project-owned files** (ADR 0018):
  the new `internal/managed/` package exposes `ApplyBlock` /
  `HasBlock`, framing the aikata-owned section between
  `# >>> aikata managed >>>` / `# <<< aikata managed <<<` markers.
  Idempotent re-runs converge; malformed-input refuses rather than
  silently corrupting the file.
- `aikata init --force` against an existing `.gitignore` merges the
  aikata-owned block in place instead of overwriting user-owned
  entries. The scaffold layer routes `.gitignore` through the
  managed writer when the target file already exists; fresh inits
  emit the template as-is.
- `aikata sync` missing-file repair semantics are now an explicit
  contract (ADR 0019): sync may add or refresh managed files but
  must never silently delete on scope narrowing. The pre-v0.7.2
  behaviour was already correct; the ADR pins it and a new test
  (`TestRun_UpstreamRemoved_DoesNotDelete`) guards against
  regression.
- `docs/adoption.md` — adoption guide for repositories that already
  have `AGENTS.md`, hand-written `CLAUDE.md` / `.cursor/rules/`, a
  `.gitignore`, `docs/memory/`, or a legacy `.ai/` config before
  running aikata.

### Changed

- `internal/scaffold/scaffold.go` `writeAll` consults a new
  `isManagedAppendPath` allowlist before each write; only
  `.gitignore` is on the list today. Adding a new managed-append
  target requires an ADR 0018 update.

## [0.7.1] - 2026-05-29

Second sub-release of the v0.7.x line. Ships the purpose-based
post-init command surface that the schema-v2 `components:` block in
v0.7.0 unlocks. `aikata enable <capability>` is the new home for
durable project features; `aikata new <artifact>` stamps one-off
authoring scaffolds. The pre-v0.7.1 `aikata add <component>` is
removed outright without a compatibility alias (ADR 0017). The
third intent-scoped verb, `aikata expand <tier>`, is intentionally
deferred until `extended` exists or a real project surfaces the
need.

### Added

- **Purpose-based post-init CLI split** (ADR 0017): `aikata enable
  <capability>` persists durable project capabilities (memory, ui,
  api, tdd, changelog, monorepo, stack `<name>`, ai-tool `<name>`)
  and flips the corresponding schema-v2 `components.*` flag or
  appends to `ai_tools:` / `stacks:`. `aikata new <artifact>` stamps
  one-off authoring scaffolds (`adr "<title>"`).
- `aikata enable monorepo` — schema-v2 capability wrapper around the
  existing monorepo renderer. Flips `components.monorepo: true` in
  `.aikata/aikata.yaml` and writes the `docs/monorepo.md` + `apps/`
  scaffold.
- `aikata list capabilities` and `aikata list artifacts` — separate
  enumerations matching the `enable` / `new` split. Both share the
  versioned `--json` envelope used by `doctor` / `update` / `sync`.

### Changed

- `enable`-tier components (memory, ui, api, tdd, changelog,
  monorepo) now also set the matching schema-v2 `components.*` field
  in `.aikata/aikata.yaml` via the new `EnableComponentInConfig`
  helper. The v0.7.0 OR-merge picks up the explicit signal, so a
  subsequent `aikata sync` no longer relies on manifest path
  inference for components touched post-init.
- `aikata enable stack` and `aikata enable ai-tool` switched from
  `config.Load` to `config.LoadMigrated`, so the v1 → v2 lazy
  migration (ADR 0016) runs as a side-effect of any post-init write
  that touches `.aikata/aikata.yaml`.

### Removed

- **`aikata add <component>`** is removed without a compatibility
  alias. Per ADR 0017, the v0.x window is small enough to absorb a
  clean rename, and keeping the surface area small is more important
  before v1.0. Users migrate to `aikata enable <capability>` for
  durable features and `aikata new <artifact>` for authoring
  scaffolds. `aikata list components` is replaced by
  `aikata list capabilities` / `aikata list artifacts`.

### Deferred

- **`aikata expand <tier>`** stays unimplemented (ADR 0017): with
  only `standard` as a meaningful target and the semantics still
  open for projects init'd as `minimal`, the verb is held until
  `extended` exists or a real project surfaces the need. The roadmap
  reflects the deferral.

## [0.7.0] - 2026-05-29

Schema-and-adoption hardening line opens. v0.7.0 lands the first item:
`.aikata/aikata.yaml` schema v2 with an explicit `components:` block.
Optional template-scope (`memory`, `ui`, `api`, `tdd`, `changelog`,
`monorepo`) is now recorded declaratively instead of being inferred
from manifest file paths. A v1 → v2 forward migrator runs lazily — the
first writer (`aikata generate`, `aikata sync`, `aikata doctor --fix`)
that touches an existing project rewrites the file into the new
shape, and legacy v1 reads continue to work through the rest of the
v0.x line. ADR 0016 documents the schema and the migration
framework's extension point.

### Added

- **`.aikata/aikata.yaml` schema v2** (ADR 0016): a typed `components:`
  block (`memory`, `ui`, `api`, `tdd`, `changelog`, `monorepo`) records
  optional template-scope intent declaratively, replacing manifest path
  inference as the canonical source. A v1 → v2 migrator lifts the legacy
  `features.tdd` / `features.monorepo` keys into the new block; legacy
  v1 reads continue to work for the rest of the v0.x line so projects
  upgrade lazily on the next writer run (`aikata generate`, `aikata
  sync`, `aikata doctor --fix`).
- `aikata sync` scope derivation OR-merges `cfg.Components.*` with the
  existing manifest path inference and legacy `features.*` keys, so
  schema-v2 projects, in-flight v1 projects, and projects with stale
  manifests all converge to the same scope.

### Changed

- ROADMAP: move the pending channel-publication work (Homebrew tap,
  npm wrapper / `npx aikata`, Claude Code marketplace listing, and
  native `aikata update --apply`) out of the v0.6.x line and into
  v0.8.x. v0.6.x is now closed at v0.6.3 unless a critical patch is
  needed.
- ADR 0015: accept first-party aikata skill / plugin / extension
  distribution as CLI wrappers, schedule universal `npx skills add`
  support for v0.8.x, keep source artifacts under `dist/`, and reject
  "aikata agent" as a runtime personality.
- ROADMAP: add v0.7.x as a focused schema/adoption hardening line
  before v0.8.x channel publication and v1.0. The planned scope is
  schema v2, the purpose-based `enable` / `expand` / `new` CLI split,
  missing-file repair semantics for `aikata sync`, an existing-repo
  adoption guide, and managed-append semantics for project-owned
  generic files such as `.gitignore`; memory projection and
  third-party skill catalog management stay out of v0.7.x.
- ADR 0003: record the planned application of managed-block append
  rules to project-owned generic files such as `.gitignore`; the
  exact block marker text and target file list defer to a follow-up
  ADR in v0.7.2.
- Open questions: add Q-INTEROP-04 to track managed-append rules for
  existing generic files. Q-DESIGN-09 is resolved by ADR 0016.

## [0.6.3] - 2026-05-28

Scope-derivation release. `aikata sync` now reads from an ordered
hierarchy (defaults → `.aikata/aikata.yaml` → `.aikata/manifest.yaml`
→ CLI overrides) instead of the hard-coded "preset=standard / no
opt-ins" rebaseline fallback that v0.6.1 left in place. Four new
transient override flags round out the surface for one-off scope
changes. ADR 0013 documents the hierarchy and the
transient-by-design semantics.

### Fixed

- **`aikata sync --rebaseline` now honours `aikata.yaml`'s `stacks`
  and `features.monorepo` / `features.tdd`** when seeding the
  manifest. Previously the rebaseline path hard-coded
  `preset="standard"` with all opt-ins false, silently dropping
  per-project stack and monorepo preferences from the manifest. The
  new scope-derivation hierarchy is documented in ADR 0013.

### Changed

- **`aikata sync` reads `aikata.yaml` even when the manifest is
  present** and OR-merges its stacks / monorepo / tdd preferences on
  top of `inferFlags`. This rescues post-init opt-ins the manifest
  may not have grown yet (especially for v0.4.x projects upgraded to
  v0.6.x). ADR 0013 spells out the precedence (CLI > manifest >
  aikata.yaml > defaults).
- **`aikata add stack <name>` now records the stack guide in the
  manifest even when `docs/stacks/<name>.md` already exists on
  disk** (e.g. a v0.4.x project with a hand-rolled stack guide). The
  manifest hash is the template's, not the on-disk content's — which
  makes any user customisation register as `user-only-edit` on the
  next sync rather than `upstream-added` / conflict. Restores
  consistency with the singleFile / memory components (ADR 0014).
- **`aikata sync` gained four one-off scope-override flags**:
  `--preset <name>` / `--lang <en|ja>` / `--stack <name>`
  (repeatable) / `--with-monorepo` (use `--with-monorepo=false` to
  force-disable). Overrides apply to a single invocation only and
  are never written back to the manifest or `aikata.yaml`; the
  prescribed way to make a change persistent stays
  `aikata add <component>` or hand-editing `aikata.yaml`. See
  ADR 0013.

## [0.6.2] - 2026-05-28

Two coordinated quality-of-life improvements for the v0.6 line: a
high-value `ROADMAP.md` preset template so scaffolded projects have a
first-class place to describe their direction, and a fix that makes
`aikata add <component>` write entries to `.aikata/manifest.yaml` so
subsequent `aikata sync` runs correctly preserve customisations
instead of treating add'd files as `upstream-added`. Scope-derivation
work (ADR 0013) and the related override flags shipped under
`[Unreleased]` and will tag as v0.6.3 next.

### Added

- **`ROADMAP.md` template** added to the `standard` / `flutter` /
  `typescript` presets (ja + en). Scaffolded projects now ship with a
  ROADMAP placeholder so agents have a first-class entry point for
  "where is this project going?" alongside SPEC / ARCHITECTURE /
  GLOSSARY. `minimal` preset is deliberately untouched. Existing
  projects pick up the template via `aikata sync` once the next normal
  3-way merge runs against the new manifest entry.

### Fixed

- **`aikata add <component>` now records the added files in
  `.aikata/manifest.yaml`.** Previously `add memory` / `add ui` / `add
  api` / `add tdd` / `add changelog` / `add stack <name>` wrote files
  to disk but left the manifest stale, causing the next `aikata sync`
  to treat those files as `upstream-added` and potentially overwrite
  any user customisation. With the manifest updated alongside the
  write, subsequent syncs correctly classify customisations as
  `user-only-edit` and preserve them. New ADR 0014 documents this as
  the "manifest is a living record" invariant.

## [0.6.1] - 2026-05-26

Unscheduled patch release. Headline fix is `aikata sync --rebaseline`:
v0.6.0 walked into a 2-way diff path with an empty ancestor table and
silently wrote `<<<<<<<` / `>>>>>>>` conflict markers into every
customised source file. v0.6.1 makes `--rebaseline` non-destructive
(seeds the manifest only; never touches source files) and fixes a
second `install.sh` footgun where an older `aikata` earlier on `$PATH`
would silently shadow the freshly installed binary.

The v0.6.1 ROADMAP slot was originally channel publication (Homebrew
tap, npm, marketplace, native `update --apply`); that work was later
deferred to v0.8.x (v0.6.2 became "ROADMAP & manifest hygiene",
v0.6.3 became "sync scope derivation").

### Fixed

- **`aikata sync --rebaseline` no longer writes conflict markers into
  user-customised files.** In v0.6.0, running `--rebaseline` on a
  pre-v0.5 project performed a 2-way diff between current on-disk
  content and the upstream rendering, treating every customised file
  as a conflict and wrapping it in `<<<<<<<` / `>>>>>>>` markers.
  Rebaseline is now non-destructive: it writes the manifest from the
  current upstream rendering (matching what `aikata init` would write
  for a fresh project) and exits without touching any source file.
  The user's customisations then appear as `user-only-edit` on the
  next `aikata sync` and are preserved. See ADR 0011 (Rebaseline
  ancestor choice) for the design rationale. (#83)
- **`aikata sync` error message clarifies that `--rebaseline` is
  non-destructive**, removing the v0.6.0 footgun where users feared
  the recommended remediation would overwrite their files. (#83)
- **`scripts/install.sh` warns when another `aikata` shadows the
  freshly installed binary.** Previously a stale `~/go/bin/aikata`
  earlier on `$PATH` would silently win over the newly installed
  `~/.local/bin/aikata`, so `aikata --version` kept reporting the old
  version after a successful install. The script now compares
  `command -v aikata` against `${INSTALL_DIR}/${BINARY}` and prints a
  remediation hint when they differ. (#82)

### Changed

- `dist/README.md` clarifies the supported scope of the `dist/`
  directory for Codex skills and third-party skill marketplaces; no
  behaviour change. (#81)

## [0.6.0] - 2026-05-26

Packaging-and-distribution milestone (partial). Ships the
agent-doable subset of the v0.6 ROADMAP entry: monorepo
scaffolding, install-source metadata foundation, and a Claude Code
plugin scaffold. Homebrew tap, npm wrapper, and plugin-marketplace
listing are deferred to v0.8.x because they require maintainer actions
outside this repo. The v0.6.1 slot was reused for the
`aikata sync --rebaseline` regression fix, v0.6.2 for ROADMAP &
manifest hygiene, and v0.6.3 for sync scope derivation — see the
corresponding sections.

### Added

- `aikata init --monorepo` — scaffold a project as a monorepo with
  nested per-app `AGENTS.md` files (`apps/_example/AGENTS.md`),
  an `apps/README.md` quick-start, and `docs/monorepo.md` explainer.
  Flips `features.monorepo: true` in `.aikata/aikata.yaml`.
  Interactive prompt grew a matching question.
- `internal/install` — Source enum + `Detect(exePath)`
  reading build-time ldflag, sibling `aikata.install-source` file,
  `runtime/debug.ReadBuildInfo`, then falling back to `unknown`.
  aikata never writes the file; install channels own it.
- `scripts/install.sh` — writes
  `${INSTALL_DIR}/aikata.install-source` after placing the binary.
- `dist/claude-code/plugin/` — plugin scaffold bundling the
  v0.3.1 skill (byte-identical copy) with four slash commands:
  `/aikata-init`, `/aikata-generate`, `/aikata-doctor`,
  `/aikata-sync`. `plugin.json` enforces `requires.minVersion`
  v0.6.0.
- `docs/adr/0012-memory-projection-deferral-extended.md` — defers
  memory projection past v0.6 with a concrete revisit trigger.
  Supersedes ADR 0010's "ship in v0.6 if stable" guidance.

### Changed

- ROADMAP.md splits the v0.6 entry into the repository-local v0.6.0
  release and a later channel-publication line (now v0.8.x:
  Homebrew tap, npm, marketplace, `--apply` self-update). The
  distribution-surface table records v0.6.0 and the deferred channel
  row separately.
- README ADR index updated through ADR 0012.

### Notes

- `internal/install.Detect()` ships as the **recording** half only.
  Native `aikata update --apply` self-update lands in v0.8.x
  alongside Homebrew / npm channels so the upgrade flow can be
  tested against real installs.
- `--monorepo` is orthogonal to the v0.4 single-file components.
  A `--monorepo --with-memory` project gets both layers without
  special-case coupling.

## [0.5.0] - 2026-05-26

Headline feature: `aikata sync`. A long-lived aikata project can now
pull newer template content without losing user edits. The merge is
documented in ADR 0011 and lives in `internal/sync/`.

### Added

- `aikata sync` — 3-way diff-merge against `.aikata/manifest.yaml`.
  User edits are preserved; upstream-only changes auto-apply; true
  conflicts get git-merge-style file-level markers
  (`<<<<<<<`, `|||||||`, `=======`, `>>>>>>>`). Exit code 2 when
  conflicts were written so CI loops can distinguish "merge needed"
  from "merge failed".
- `aikata sync --rebaseline` — seeds a manifest from current on-disk
  state for projects that pre-date v0.5. One-shot operation; the
  next normal sync uses the just-seeded ancestor.
- `aikata sync --dry-run` — preview the merge plan without writing
  anything to disk. Exits 0 even when conflicts are reported so CI
  can sample drift safely.
- `aikata sync --json` — versioned envelope shared with `doctor` /
  `list` / `describe` / `update`:
  `{version: 1, kind: "sync", files: [...], summary: {...}}`.
- `aikata doctor --strict` — treats warning-level findings as
  exit-3 failures. Default behaviour (errors only) is unchanged; the
  flag is opt-in and is what the new dogfood CI gate uses.
- `internal/config/manifest.go` — `Manifest` / `ManifestFile` types,
  `BuildManifest` (deterministic, path-sorted), Marshal / Unmarshal,
  Save / Load (atomic write), `HashContent` (SHA-256, hex). Written
  by `aikata init` at scaffold time and consumed by `aikata sync`.
- `internal/config/schema_migrate.go` — `AikataYamlMigrator` registry
  and `MigrateAikataYaml` / `LoadMigrated` entry points. v0.5 ships
  with zero registered migrations (v1 is the only schema in the
  wild); v2+ lands as one map row plus the migrator function.
- `internal/sync/` — new package implementing the merge core
  (`Run`, `classifyAndMerge`, `mergeThreeWay`, `conflictMarkers`,
  `derivePlan` / `inferFlags`). The cobra layer is the only consumer.
- `internal/scaffold.Render(opts)` — render-only sibling of `Run`
  used by `aikata sync` to re-render upstream templates without
  touching the filesystem. `Run` continues to do the full
  scaffold-then-write flow via a shared `renderInto` core.
- `docs/adr/0011-aikata-sync-design.md` — accepted ADR locking in
  the four design decisions: templates-only scope (no generated
  artifacts), `.aikata.conflict`-style markers, schema migration
  built into `sync`, and `.aikata/manifest.yaml` as the 3-way
  ancestor.

### Changed

- `aikata init` now writes `.aikata/manifest.yaml` alongside
  `.aikata/aikata.yaml`. The manifest captures the SHA-256 of every
  template-derived file at render time so `sync` can do a real 3-way
  merge instead of a noisy 2-way diff.
- CI workflow runs `aikata doctor --strict` on every OS leg and now
  asserts `aikata generate` is byte-identical to the committed
  `CLAUDE.md` / `.cursor/rules/main.mdc` (Unix legs; Windows skipped
  for line-ending parity with the existing `go mod tidy` exception).
  This makes the v0.5 dogfooding milestone binding rather than
  advisory.

### Notes

- Files written by `aikata add <component>` post-init are not yet
  appended to the manifest. They are visible to `aikata sync` only
  through a 2-way diff against the latest template. Tracking issue
  / v0.5.x follow-up.
- Conflict markers are emitted at file granularity (the entire body
  is wrapped). Line-level diff3 is deferred to a v0.5.x follow-up
  pending real-world feedback.
- Dogfood gate currently runs after build + tests. If a contributor's
  edit forgets to rerun `aikata generate`, the byte-identical check
  blocks the merge with an actionable diff.

## [0.4.2] - 2026-05-25

Lightweight follow-up that lands the read-only half of the ADR 0009
`aikata update` surface. Self-update (binary overwrite) remains
scheduled for v0.6 alongside installer-source metadata.

### Added

- `aikata update --check` — opt-in release check against
  `api.github.com/repos/shigindo-inc/aikata/releases/latest`.
  Reports the running version, the latest published release, and a
  generic upgrade guidance block covering `go install`, the install
  script, and manual GitHub Release download. Exits 0 on every
  outcome (up-to-date / update-available / dev-build /
  ahead-of-latest); only network or parse failures exit 1.
- `aikata update --check --json` — versioned envelope matching the
  shape used by `doctor` / `list` / `describe`:
  `{version: 1, kind: "update-check", current, latest, status,
  release_url}`.
- `aikata update` (no flag) — prints a notice that self-update is
  planned for v0.6 and directs users at `--check`. Exits 0.
- New `internal/release` package — minimal in-house semver parser
  and GitHub Releases client with an injectable endpoint for
  tests. v0.6 self-update will reuse both.

### Changed

- ROADMAP: v0.4.1 follow-up list cleaned up. `--check` moved to the
  shipped v0.4.2 section; installer-source metadata and
  installer-managed self-update relocated to v0.6 packaging cycle so
  they ship alongside the Homebrew / npm channels they depend on.

### Notes

- Pre-release / pseudo-version inputs (e.g. local `go build` from a
  dirty checkout) are classified as dev-build for now. aikata does
  not ship semver pre-releases yet; the comparator learns the
  distinction when one does.
- The GitHub API is hit unauthenticated. The 60 req/h rate limit is
  ample for human-invoked use; avoid calling `aikata update --check`
  from CI loops.

## [0.4.1] - 2026-05-25

Second wave of v0.4 — closes the remaining five `aikata add`
components and brings `aikata init`'s optional-feature flag set to
flag / prompt parity. No breaking changes; defaults preserve the
v0.4.0 init tree byte-identically.

### Added

- `aikata add ai-tool <name>` — post-init counterpart of `aikata
  init --ai-tools`. Validates against `internal/generate.KnownTools()`,
  appends the tool to `cfg.AITools` (sorted), and persists via
  `config.Save`. Idempotent on re-run; the per-tool artifact is
  materialized by the next `aikata generate`.
- `aikata add ui` / `add api` / `add tdd` / `add changelog` — four
  single-file optional components emitting `UI.md` / `API.md` /
  `docs/testing.md` / `CHANGELOG.md` respectively. Each refuses to
  clobber an existing file; re-run is a no-op + notice on Stderr.
  Implemented through a shared `singleFile` helper so a future
  optional component is a one-line registry entry.
- `aikata init --with-ui` / `--with-api` / `--with-tdd` /
  `--with-changelog` flags. Each gates the corresponding component
  into the init-time tree. The matching interactive prompt asks one
  y/N question per flag (default N); explicit flags silently skip
  the question.

### Changed

- `scaffold.Run` dispatch for optional components is now a small
  table (`optionalSpecs`) covering memory plus the four new
  single-file components. Adding the next component is one row plus
  its existing `components.Render<Name>` shim — scaffold itself
  stays component-agnostic.
- `internal/cli/prompt.go` consolidates the y/N questions behind a
  shared `askYesNo` helper. The order matches `scaffold.Run`'s
  dispatch table.
- SPEC.md §4.1 and ARCHITECTURE.md §3.2 "First shipped: v0.4.1"
  markers replaced with the as-shipped wording.
- Repository dogfood: aikata's own configuration moved from
  `.ai/aikata.yaml` to `.aikata/aikata.yaml`. The legacy resolver
  fallback remains for downstream projects (retirement scheduled for
  v1.0 per ADR 0008).

### Verified

- Every v0.4.0 golden tree (`standard` / `minimal` /
  `flutter` / `typescript` / `*-with-memory*` / `*-ja*`) remains
  byte-identical. New `standard-with-extras/` fixture covers the
  four `--with-*` flags together.
- `aikata doctor` on the aikata repository reports zero errors and
  zero warnings post-merge (`config.legacy-path` warning falls
  silent).

## [0.4.0] - 2026-05-24

First wave of v0.4 — authoring ergonomics for existing aikata
projects. Users can now add ADRs, stack guides, and the long-term
memory slot post-init without re-running `aikata init`.

### Added

- `aikata add <component>` — new cobra parent that dispatches to a
  registry-driven set of components. The parent is open/closed: new
  components register themselves and the leaf subcommand appears
  automatically. Currently active components:
  - `aikata add adr "<title>"` — auto-numbered ADR skeleton under
    `docs/adr/NNNN-<slug>.md`. Title is slug-cased via the shared
    `templates.Kebab` helper; numbering uses the v0.3 `internal/adr`
    helper. Duplicate slugs (at any number) are refused.
  - `aikata add stack <name>` — adds `docs/stacks/<name>.md` and
    appends the stack to `.aikata/aikata.yaml` `stacks:`. Bundled
    stacks (`flutter`, `typescript`) reuse their preset template;
    re-running on an already-registered stack is a no-op + notice and
    user-edited files are never clobbered.
  - `aikata add memory` — opt-in equivalent of `aikata init
    --with-memory` for projects that did not enable it at init time.
    Idempotent: existing files are preserved.
- `aikata list components` — enumerates the components registry with
  the same versioned `--json` envelope as `list presets|stacks|ai-tools`.
  Reserved entries show a `(reserved)` suffix in text output.
- `aikata add --dry-run` — shared flag on every leaf subcommand;
  prints the plan to stdout without writing.
- `internal/components` — the SSOT for the components registry,
  consumed by `aikata add`, `aikata list components`, and the
  scaffold integration for `aikata init --with-memory`. The Memory
  renderer previously hard-coded in `scaffold.addMemoryArtifacts`
  now lives here so init-time and add-time emit byte-identical
  output.
- `internal/config.Save(root, cfg)` and `internal/config.Load(root)`
  — atomic write / load pair used by the new add subcommands when
  mutating `.aikata/aikata.yaml`.
- `internal/templates.LangDir(base, lang)` and `templates.Kebab(s)`
  — lifted out of scaffold so the components package can share one
  implementation.
- `docs/adr/0010-memory-projection-deferred-to-v0-6.md` — records
  the v0.4 investigation of ADR-0004 option δ (mirroring
  `docs/memory/` into Claude / Cursor memory channels). Decision:
  ship the authoring surface in v0.4 (this release), defer the
  projection itself to v0.6 where the per-tool plugin spec will
  own it.

### Changed

- `internal/scaffold.Stacks()` is removed. The bundled stack list is
  now sourced from `components.Stacks()` so listing and adding share
  one slice (SSOT).
- `scaffold.addMemoryArtifacts` is gone; `scaffold.Run` calls
  `components.RenderMemory` instead. Existing init golden trees
  remain byte-identical (verified by the unchanged scaffold tests).

## [0.3.2] - 2026-05-24

### Changed

- New projects scaffolded by `aikata init` now store their config at
  `.aikata/aikata.yaml` instead of `.ai/aikata.yaml`, completing the
  ADR 0008 migration scheduled in v0.3.0. Existing projects continue
  to load from `.ai/aikata.yaml`; readers prefer the new path when
  both are present.

### Added

- `internal/config` gains a path resolver
  (`Resolve(root) (path, isLegacy, error)`) plus atomic move helper
  `MoveLegacyToPrimary`, used by `aikata generate` and `aikata doctor`.
- `aikata generate` auto-migrates `.ai/aikata.yaml` to
  `.aikata/aikata.yaml` on first run when only the legacy path
  exists, printing a single `notice:` line to stderr. Failures
  degrade to a warning and the run continues against the legacy
  file so user work is never blocked.
- `aikata doctor` reports legacy-path projects as a warning with
  `Code: "config.legacy-path"`. `aikata doctor --fix` performs the
  same atomic move; the warning falls silent once the primary path
  exists.
- Template README / ARCHITECTURE / .gitignore strings for the
  standard, flutter, and typescript presets reflect the new path
  (English + Japanese template sets).

### Removed

- The hard-coded `.ai/aikata.yaml` string in `aikata generate`'s
  error path is replaced by `config.PrimaryPath(target)`; the legacy
  path keeps working through fallback only.

## [0.3.1] - 2026-05-24

### Added

- `aikata completion bash|zsh|fish|powershell` emits a cobra-generated
  completion script. The Long help embeds activation snippets for each
  shell so installation is one copy-paste.
- `aikata list presets | stacks | ai-tools` enumerates the identifiers
  init accepts; reserved `extended` is surfaced with a `(reserved)`
  suffix so its v1.0 status is discoverable today.
- `aikata describe preset <name>` returns the long-form description,
  status, and supported languages. Both `list` and `describe` accept
  `--json` with the same versioned envelope as
  [`aikata doctor --json`](./SPEC.md#43-aikata-doctor).
- `dist/claude-code/skill/SKILL.md` — a minimal Claude Code skill that
  teaches Claude when to call `aikata init / generate / doctor` and how
  to parse `aikata doctor --json`. Ships as the `aikata-skill.md`
  release asset for one-line install with `curl`.
- `CONTRIBUTING.md` adds a short human-friendly entry for external
  contributors with the quick-start build, PR checklist, and ADR
  workflow. `AGENTS.md` stays the canonical operational source.

### Changed

- Roadmap / spec command semantics updated: `aikata update` is reserved
  for updating the aikata CLI itself, while the future template
  diff-merge command is renamed to `aikata sync`
  ([ADR 0009](./docs/adr/0009-update-command-owns-cli-version-updates.md)).
- README "Install" gains Shell completion and Claude Code skill
  subsections; "Contributing" now points at the new CONTRIBUTING.md.

## [0.3.0] - 2026-05-24

### Added

- ADR 0007 records the document-taxonomy decision that built-in presets
  must not generate a generic `DESIGN.md`; product requirements stay in
  `SPEC.md`, technical design in `ARCHITECTURE.md`, decision rationale in
  ADRs, stack conventions in `docs/stacks/`, and UI / UX guidance in
  optional `UI.md`.
- ADR 0008 schedules a v0.3.x migration of aikata-owned configuration
  from `.ai/aikata.yaml` to `.aikata/aikata.yaml`. New `init` output
  will write to the new path; readers fall back to the legacy `.ai/`
  path with a deprecation warning through v0.x. `ARCHITECTURE.md` and
  `GLOSSARY.md` are updated to describe both paths and `ROADMAP.md`
  v0.3 lists the migration work item.
- New `internal/adr` package centralizes the `NNNN-slug.md` ADR
  filename convention. `Scan`, `Next`, and `Filename` will be reused
  by the upcoming `aikata add adr` command (v0.4) and `aikata doctor`.
- `aikata doctor` gains an `adr-numbering` check that reports
  duplicate ADR numbers and gaps in the `0001..max` range at
  `LevelInfo`. Findings stay advisory because the project may
  legitimately retire a number.
- `aikata init` exposes `--ai-tools` (comma-separated `claude | cursor
  | codex`, default `claude`). The value flows into the generated
  `.ai/aikata.yaml`. Unknown tools are rejected with a clear error.
- `aikata init` interactive prompt is brought to parity with the
  non-interactive flag surface for v0.3. It now asks about document
  language and AI tools in addition to project name, preset, and
  long-term memory. Questions whose flag was explicitly set on the
  command line are silently skipped. The optional-feature questions
  (UI / API / TDD / changelog) and OSS-intent question are recorded
  as Q-PROMPT-01 in `docs/decisions/open-questions.md` and land
  in v0.4 alongside their matching `--with-*` flags.
- `aikata doctor --json` emits a versioned machine-readable report on
  stdout. Schema version `1` with `issues[]` and `summary{errors,
  warnings, info}`; `line` and `code` are omitted when empty. The
  schema is documented in SPEC.md §4.3. Combine with `--fix` to get
  the post-fix report on a clean stream.
- `aikata doctor --fix` repairs the trivially-fixable subset of
  issues: missing-frontmatter blocks are scaffolded with placeholder
  values, missing required keys (`project`, `status`, `version`,
  `updated`, `audience`) are appended into the existing block, and
  stale `updated:` values are bumped to today. Combine with
  `--dry-run` to preview the count without writing files. Other
  findings (broken links, deprecated-ADR references, env-example
  drift) remain manual.

### Changed

- `ARCHITECTURE.md` and `ROADMAP.md` now describe `UI.md` as the future
  home for UI / UX / product-design guidance and explicitly steer future
  work away from a catch-all `DESIGN.md`.
- `aikata --version` output is now normalized to the v-prefixed tag
  form (`vX.Y.Z`) across install channels. GoReleaser binaries
  previously reported the bare semver string while `go install`
  reported the v-prefixed module version; both paths now agree.
  `cmd/aikata/main.go` guards the format defensively even when ldflags
  pass an unprefixed string.

## [0.2.1] - 2026-05-24

### Added

- v0.2.1 — onboarding patch: `scripts/install.sh` is a POSIX shell
  installer that detects the host OS / architecture, downloads the
  matching release archive, verifies its SHA-256 against
  `checksums.txt`, and drops the binary into `$HOME/.local/bin`
  (override with `AIKATA_INSTALL_DIR`). Pinning a tag via
  `AIKATA_VERSION=vX.Y.Z` skips the unauthenticated GitHub API call
  that resolves the latest release. Supported targets:
  linux/{amd64,arm64} and darwin/{amd64,arm64}; Windows users continue
  to use the manual download path.
- v0.2.1 — `README.md` Install section now documents the one-line
  convenience path
  (`curl -fsSL .../scripts/install.sh | sh`) alongside the manual
  download + checksum-verify path. `docs/japanese-users.ja.md` mirrors
  the addition.
- v0.2.1 — `.github/workflows/ci.yml` adds an `install-script` job
  that runs `scripts/install.sh` on `ubuntu-latest` and `macos-latest`
  and asserts `aikata --version` succeeds. The job pins
  `AIKATA_VERSION` to the previous release so PRs can verify the
  installer end-to-end without depending on an unreleased tag.
- ADR 0006 records the locale policy: aikata's own repository keeps
  English canonical documentation, `--lang ja` generated templates
  remain first-class, and Japanese repository documentation is a focused
  access layer rather than a full mirror.
- `docs/japanese-users.ja.md` provides a Japanese entry point for
  installation context, `--lang ja` usage, and support-language
  expectations.

### Changed

- `ROADMAP.md` rewritten to reflect shipped milestones (Phase 1, v0.1,
  v0.2 marked released with their actual deliverables) and resequenced
  to split the previously-overloaded v0.3 into focused phases:
  - **v0.2.1** — onboarding patch carrying only the `curl -fsSL ... | bash`
    install script + README "Install" rewrite. External-only, no CLI
    behaviour change, so it can ship ahead of the next feature cycle.
  - **v0.3** — lightweight quality-of-life follow-up: `doctor --fix` /
    `--json`, ADR auto-numbering helper, `aikata completion`,
    `aikata list` / `describe`, the minimal Claude Code `SKILL.md`,
    `CONTRIBUTING.md` for this repo.
  - **v0.4** — authoring ergonomics: `aikata add` split into a
    first-wave (`adr`, `stack`, `memory`) and second-wave (`ai-tool`,
    `ui`, `api`, `tdd`, `changelog`); the matching `--with-*` init
    flags; the memory generate-projection investigation.
  - **v0.5** — `aikata sync` interactive diff-merge gets its own
    release cycle (the single largest feature on the roadmap).
  - **v0.6** — repository-local packaging work: `--monorepo`, Claude
    Code plugin scaffold (slash commands), install-source metadata, and
    the memory-projection deferral decision.
  - **v0.8.x** — channel publication: npm wrapper, Homebrew tap,
    Claude Code marketplace listing, native `update --apply`.
  - **v1.0** — `--oss` flag pack expanded to include
    `CODE_OF_CONDUCT.md` and GitHub issue / PR templates; plugin /
    skill distribution explicitly extended to Cursor / Gemini / VS
    Code.
- `ROADMAP.md` "Dogfooding milestone" gate moved from v0.3 to v0.5 and
  given three concrete pass criteria (doctor clean, `aikata init` build
  in CI, generated AI-tool artifacts byte-identical) so it stops being
  aspirational.
- `ROADMAP.md` "Out-of-scope" gains an explicit deflection for "aikata
  as a Claude Code *agent*" (distinct from skill or plugin) to prevent
  future scope creep into runtime-personality territory.
- `ROADMAP.md` "Distribution surface" matrix updated to track install
  channels across v0.1 → v1.0 including the new v0.2.1 / v0.5 / v0.6
  rows.
- `README.md` install section restructured: a new top-level "Install"
  block leads with the pre-built binary path (with per-platform asset
  table and explicit checksum step) and labels it "Recommended — no
  Go toolchain". `go install` is demoted to "From source" with the Go
  1.21+ requirement called out explicitly. This addresses the
  long-standing ambiguity that suggested Go was required to use aikata.
- `docs/japanese-users.ja.md` mirrors the new install guidance with a
  short Japanese summary pointing to the English table for per-asset
  detail.

## [0.2.0] - 2026-05-23

### Fixed

- `aikata --version` now falls back to Go build info when the release
  ldflags value is absent, so `go install github.com/shigindo-inc/aikata/cmd/aikata@latest`
  can report the resolved module version instead of `0.0.1-dev`.

### Added

- v0.2 Task 13 — `aikata doctor` initial release (read-only):
  - New `aikata doctor` subcommand runs eight consistency checks
    against the project at the current working directory: required
    frontmatter keys, AGENTS.md link existence, ADR Deprecated
    status (must reference `Replaced by` / `Superseded by`),
    memory `memory_type` ↔ filename match, frontmatter `updated:`
    staleness (> 365 days warning), `.env.example` variables
    cross-referenced from AGENTS.md / ARCHITECTURE.md, GLOSSARY
    terms referenced from at least one other markdown file. Exit
    code 0 (clean) / 3 (errors found); warnings and infos are
    advisory and never set a non-zero exit.
  - `internal/doctor/` exposes `Run(Options) ([]Issue, error)`,
    `Format`, and `HasErrors` so future commands (`add`, `update`)
    can reuse the checks programmatically.
  - The `.github/workflows/ci.yml` matrix runs `aikata doctor`
    against this repository on every PR — aikata is the first
    project to dogfood the check.
  - `--fix` and `--json` are deferred to v0.3 per the v0.2 Plan
    (option E5).
- v0.2 Task 12 — `--lang ja` parallel-directory templates:
  - All preset / memory / ai_tools templates moved from
    `<base>/<file>` to `<base>/en/<file>` and the matching Japanese
    set added under `<base>/ja/<file>`. The parallel directory
    structure was chosen over `{{if eq .Lang "ja"}}` branching so
    translations can evolve independently without bloating template
    files (ADR-equivalent decision documented as E3 in the Task 12
    Plan section).
  - `scaffold.resolveLangDir` selects `<base>/<lang>/`, falling back
    to `<base>/en/` with a one-line stdout notice when the requested
    language has no translations. The fallback is verified by
    `TestLangFallback_UnknownLangFallsBackToEn`.
  - `generate.resolveLangTemplate` does the same for AI-tool
    artifacts (`ai_tools/<tool>/<lang>/<file>`); the
    `generate.Context.Lang()` helper reads
    `cfg.Project.Lang` (default "en") so providers do not need to
    re-derive the language. Routing covered by
    `TestRun_LangRoutesToJaTemplate` and
    `TestRun_LangFallsBackToEnForUnknownLang`.
  - **47 new ja template files** (4 presets × ~12 files +
    5 memory + 2 ai_tools) authored as Japanese originals rather
    than mechanical translations. Frontmatter and template structure
    mirror the en counterparts exactly so existing tests stay
    invariant.
  - **5 new ja golden trees** (`minimal-ja/`, `standard-ja/`,
    `flutter-ja/`, `typescript-ja/`, `standard-ja-with-memory/`).
  - **`lang_consistency_test.go`** asserts en/ja file-name set
    equality for every preset, the memory directory, and each
    ai_tool — the cheap pre-doctor guard against translation drift.
  - Existing en golden trees are unchanged: the lang directory move
    only affects template paths, not output paths, so
    `TestGolden_Minimal` / `TestGolden_Standard` / `TestGolden_Flutter`
    / `TestGolden_Typescript` and their `*-with-memory` siblings
    remain byte-identical.
- v0.2 Task 11 — `--preset typescript`:
  - New `typescript` preset under
    `internal/templates/data/presets/typescript/` ships the same
    document set shape as flutter (README / AGENTS / SPEC / ARCHITECTURE
    / GLOSSARY / `.env.example` / `.gitignore` / ADR 0001 /
    docs/tasks/current / docs/troubleshooting / docs/prompts /
    `.ai/aikata.yaml`) plus a TypeScript-specific
    `docs/stacks/typescript.md` covering tsconfig strictness,
    module-format choice, package manager, lint discipline, type
    rules (no `any`, prefer `unknown` and narrow), test runner
    selection, error subclassing, and async hygiene.
  - `cli/init.go`'s `stacksForPreset` returns `["typescript"]` for the
    new preset; `scaffold.addPresetArtifacts` emits the same
    struct-driven `.ai/aikata.yaml` as standard / flutter with
    `stacks: [typescript]`.
  - `.gitignore` covers Node / TypeScript artifacts
    (`node_modules/`, `dist/`, `build/`, `*.tsbuildinfo`, `coverage/`,
    `.next/`, `.turbo/`, etc.).
  - Interactive prompt offers `typescript` as a fourth preset choice
    (`standard | minimal | flutter | typescript`).
  - 5 new unit tests (file presence, yaml stack content, AGENTS
    reference, gitignore Node coverage, OSS scrub) plus 2 golden trees
    (`testdata/golden/typescript/`,
    `testdata/golden/typescript-with-memory/`).
  - The Do-No-Harm regression test (formerly
    `TestRun_NonFlutter_NoFlutterFootprint`) is renamed
    `TestRun_NonStack_NoStackFootprint` and asserts that
    `minimal`/`standard` outputs contain neither `flutter` nor
    `typescript` nor `docs/stacks/`.
- v0.2 Task 10 — `--preset flutter`:
  - New `flutter` preset under
    `internal/templates/data/presets/flutter/` ships a full document
    set (README / AGENTS / SPEC / ARCHITECTURE / GLOSSARY / `.env.example`
    / `.gitignore` / ADR 0001 / docs/tasks/current / docs/troubleshooting
    / docs/prompts / `.ai/aikata.yaml` via `config.Default`) plus a
    Flutter-specific `docs/stacks/flutter.md` covering lints, null
    safety, state management, widget authoring rules, async / isolate
    budget, build_runner, testing, platform channels, and accessibility.
  - `scaffold.Options` gains a `Stacks []string` field; `templateData`
    exposes it as `{{.Stacks}}` so AGENTS.md templates can render
    `docs/stacks/<stack>.md` cross-references with
    `{{range .Stacks}}`. Stack-flavored presets (currently just
    flutter) seed this implicitly via cli/init's `stacksForPreset`
    helper. The minimal / standard presets stay stack-agnostic
    (Stacks=nil), preserving the Do-No-Harm guarantee.
  - `.gitignore` covers Flutter build outputs: `build/`, `.dart_tool/`,
    `ios/Pods/`, `pubspec.lock`, etc.
  - `AGENTS.md` Read-order list uses repeated `1.` so markdown
    renderers auto-number across optional sections (stacks, memory)
    without colliding explicit numbers.
  - Interactive prompt offers `flutter` as a third preset choice.
  - 6 new tests (file presence, yaml stack content, AGENTS reference,
    gitignore Flutter coverage, OSS scrub, Do-No-Harm regression on
    minimal/standard) plus 2 golden trees
    (`testdata/golden/flutter/`, `testdata/golden/flutter-with-memory/`).
- v0.2 Task 9 — Cursor pass-through + Codex no-op:
  - `CursorProvider` emits `.cursor/rules/main.mdc`, a thin wrapper
    with `alwaysApply: true` that defers to canonical `AGENTS.md` and
    mirrors the same adaptive Read-order rendering as `CLAUDE.md`.
  - `CodexProvider` is registered for symmetry but produces zero
    files; Codex reads `AGENTS.md` directly per the 2026 spec
    (`developers.openai.com/codex/guides/agents-md`). `aikata
    generate` now prints `[codex] no files generated (reads AGENTS.md
    directly)` to stderr so the no-op is visible.
  - `internal/generate/Run` now returns `(map[string]int, error)`
    reporting per-provider file counts so the cli layer can surface
    no-op providers. Existing callers updated; the `Provider`
    interface is unchanged.
  - `docs/adr/0005-cursor-codex-pass-through.md` formalizes the
    strategy; richer glob-scoped MDC generation is deferred and
    tracked in `docs/decisions/open-questions.md` as Q-DESIGN-08.
  - aikata's own `.ai/aikata.yaml` opts into `cursor` and `codex` so
    `.cursor/rules/main.mdc` is committed to the repository,
    consistent with ADR 0002 §"Operational status" (aikata's repo
    commits self-generated artifacts).
- v0.1 release plumbing (Task 8):
  - `docs/origin/` removed pre-public-flip. The folder held the
  pre-v0.1 planning notes (`initial-design.md`, `initial-setup.md`)
  whose substance was already split into SPEC / ARCHITECTURE /
  ROADMAP / GLOSSARY / ADR / open-questions. Keeping it around added
  duplicated noise and a redundant top of the navigation tree for new
  contributors. The notes themselves are preserved in git history
  (commit `ea48abf`). References from AGENTS / SPEC / ARCHITECTURE /
  ROADMAP / README / GLOSSARY / ADR 0002 / ADR 0003 / memory/project
  are either updated to point at the operational docs or removed.
- `.github/workflows/ci.yml` matrix expanded to macOS / Linux /
    Windows × Go 1.21 (lint and `go mod tidy` are Linux-only to keep
    the matrix focused).
  - `.github/workflows/release.yml` — tag-driven (`v*`) workflow that
    runs GoReleaser.
  - `.goreleaser.yml` — cross-platform builds for linux/darwin/windows
    on amd64/arm64 (no Windows ARM64), checksum file, GitHub-driven
    changelog filtering, `-trimpath` + `-X main.version`.
  - `.gitattributes` — forces LF line endings everywhere so the
    golden trees stay byte-identical across runners.
  - `CHANGELOG.md` — promoted to `[0.1.0]`, dated.
  - `README.md` — Quickstart "planned" notice removed; CI / Release
    badges added.

## [0.1.0] - 2026-05-22

This is the first tagged release of aikata. The `Added` section below
lists the cumulative scope of the v0.1 cycle (Tasks 0 → 8 of the
post-Phase-1 roadmap).

### Added

- Operational documents split from the pre-v0.1 planning notes
  (preserved in git history at commit `ea48abf`):
  - `README.md`, `AGENTS.md`, `SPEC.md`, `ARCHITECTURE.md`, `ROADMAP.md`,
    `GLOSSARY.md`, `LICENSE`, `.gitignore`
  - `docs/adr/0001-record-architecture-decisions.md`
  - `docs/adr/0002-agents-md-as-canonical.md`
  - `docs/adr/0003-do-no-harm-policy.md`
  - `docs/decisions/open-questions.md`
- `CLAUDE.md` — Phase 1 hand-written wrapper that defers to `AGENTS.md`.
  Will be regenerated by `aikata generate` in v0.1 (see ADR 0002).

### Changed

- `LICENSE` — copyright holder set to `Satoshi Minami` (was the
  placeholder `aikata contributors`).
- `docs/adr/0002-agents-md-as-canonical.md` — Phase 1 deviation section
  expanded to document the `CLAUDE.md` wrapper, its lifetime, and the
  explicit exception to the top-level-minimalism rule.
- `AGENTS.md` — references to `docs/tasks/current.md` rewritten as
  conditional ("once it exists; introduced in v0.1"). Until then, PR
  descriptions and commit messages are the working-memory of record.
- Long-term agent memory slot introduced under `docs/memory/`:
  - `docs/memory/{README,user,feedback,project,reference}.md` —
    aikata's own dogfooding seed; format spec lives in the README
    inside that directory.
  - `docs/adr/0004-long-term-memory-slot.md` — design rationale,
    type taxonomy, Do-No-Harm compliance, and the deferral of the
    generate-projection question (option δ) to v0.3+.
  - `SPEC.md` §3 — Design Principle #8 ("Rules ≠ memory ≠ working
    state") added; §4.1 — `--with-memory` flag listed (ships v0.2).
  - `ARCHITECTURE.md` §3.2 — `--with-memory` row added with v0.2 tag.
  - `ROADMAP.md` — v0.2 gains `--with-memory` implementation, v0.3
    gains the option-δ investigation, v0.4 gains the conditional ship.
  - `AGENTS.md` — Read order extended to include `docs/memory/`; new
    Navigation matrix row "Recall user/project context"; new §4a
    explaining the rules/memory/working-state distinction.
  - `GLOSSARY.md` — new entries `long-term memory`, `memory type`,
    `memory slot`.
  - `docs/decisions/open-questions.md` — Q-DESIGN-07 registered for
    option (δ) (memory generate-projection across AI-tool memory
    channels).
- Interactive `aikata init` mode (Task 6):
  - New file `internal/cli/prompt.go` — small bufio-based prompt that
    asks for project name (skipped if already supplied), preset
    (`standard`/`minimal`, `1`/`2` also accepted, blank keeps default),
    and `--with-memory` (`y`/`yes`/`n`/`no`, blank keeps default).
  - `internal/cli/init.go` runs the prompt when stdin is a TTY and
    `--no-interactive` is not passed. When stdin is not a terminal
    (CI, pipes, `go test`) the command auto-falls-back to non-
    interactive mode so it never hangs.
  - `isTTYFunc` is a package variable so tests can swap it out for a
    deterministic answer.
  - **No new dependencies.** The original plan called for
    `charmbracelet/huh` + `lipgloss`, but huh v1 requires Go 1.23+
    and its dependency tree spans bubbletea, bubbles, x/ansi, etc.
    Both would have violated aikata's "minimal external dependencies"
    rule (ARCHITECTURE.md §10) and bumped the Go floor. A bufio-based
    prompt fits aikata's "lightweight, opinionated but small" stance
    and keeps the go directive at 1.21.
  - Tests: 8 new unit tests in `prompt_test.go` (happy path, blank
    inputs keep defaults, name skipped when supplied, empty-name
    error, unknown preset error, numeric preset choices `1`/`2`, yes/
    no variants, unknown yes/no error) + 3 new `init_test.go` tests
    (TTY auto-fallback, interactive happy path, defaults accepted).
- `aikata generate` for Claude (Task 7 — ADR 0002 migration completed):
  - New package `internal/generate` with `Provider` interface,
    registry (`Get` / `KnownTools`), `Context` struct, all-or-nothing
    `Run`. The registry exposes `claude` only in v0.1; Cursor, Codex,
    Gemini, Copilot, Windsurf land in v0.2+.
  - `ClaudeProvider` reads canonical `AGENTS.md` plus existence
    checks on README/SPEC/ARCHITECTURE/GLOSSARY/docs/memory/
    open-questions, then emits a generated `CLAUDE.md` whose Read
    order adapts to whichever docs the project ships.
  - New CLI subcommand `aikata generate` reads `.ai/aikata.yaml`
    from cwd, iterates the enabled `ai_tools`, and writes each
    provider's artifacts. Missing config maps to exit 2; unknown
    tool maps to exit 2 with the list of known names.
  - New template `internal/templates/data/ai_tools/claude/CLAUDE.md.tmpl`
    backs the generator with the same dot-helper pattern used by
    `internal/templates`.
  - `cmd/aikata`'s root command now wires `generate` alongside `init`.
  - aikata's own repository ships `.ai/aikata.yaml` (overriding
    `docs.generate_gitignore` to `false` per ADR 0003) and migrates
    `CLAUDE.md` from the Task 1 hand-written wrapper to the
    generator output.
  - `docs/adr/0002-agents-md-as-canonical.md` updated to "Operational
    status (Task 7 shipped)", with the migration diff documented
    inline.
  - Tests: 8 unit tests in `internal/generate` (registry,
    unknown-tool error, empty-tools error, no-AGENTS-MD error,
    artifact production, adaptive read order, OSS scrub) + 4
    integration tests in `internal/cli` (`aikata generate` end-to-end
    after init, exit-code mapping, help mention).
- `aikata init --with-memory` opt-in (Task 5A — ADR 0004 (γ) ships):
  - 5 new memory templates under `internal/templates/data/memory/`
    (`README`, `user`, `feedback`, `project`, `reference` — each with
    matching `memory_type` frontmatter).
  - `scaffold.Options` gains `WithMemory bool`; the new
    `addMemoryArtifacts` walks `memory/` in the embedded FS and adds
    `docs/memory/*.md` to the rendered set.
  - `templateData` helper centralizes the template-fields contract.
  - `internal/cli/init.go` accepts `--with-memory` (boolean, default
    false). Composes with both `--preset minimal` and `--preset
    standard`.
  - Standard preset's `AGENTS.md.tmpl` gains `{{if .WithMemory}}`
    branches in Read order and Navigation matrix (`Recall user /
    project context` row). Minimal preset's `AGENTS.md.tmpl` gains a
    Read order branch for `docs/memory/`. Standard preset's
    `docs/tasks/current.md.tmpl` gains a conditional mention of
    long-term memory.
  - New tests: 4 scaffold tests (with-memory file set, memory_type
    matches filename, standard AGENTS references memory, Do-No-Harm
    regression for both presets), 2 init tests (with-memory generates
    dir, without-memory omits dir), 2 golden snapshots
    (`minimal-with-memory`, `standard-with-memory`).
  - `Makefile` gains `update-golden` target (`go test ... -update`).
  - `docs/decisions/open-questions.md` Q-DESIGN-07 updated: scope (γ)
    shipped; (δ) AI-tool memory-channel projection still deferred.
- `aikata init --preset standard` (Task 5):
  - New package `internal/config` with `AikataYaml` struct, `Default`,
    `Marshal`, `Unmarshal`, version constant; schema matches
    `ARCHITECTURE.md` §4.1.
  - 11 standard-preset templates under
    `internal/templates/data/presets/standard/` covering
    README/AGENTS/SPEC/ARCHITECTURE/GLOSSARY plus `.env.example`,
    `.gitignore`, `docs/adr/0001-...`, `docs/tasks/current.md`,
    `docs/troubleshooting.md`, `docs/prompts.md`.
  - `internal/scaffold/scaffold.go` gains `addPresetArtifacts` which
    injects `.ai/aikata.yaml` (struct-driven, not template-driven) for
    the standard preset.
  - `aikata init` default preset switched from `minimal` to `standard`
    (SPEC.md §4.1 default).
  - New dependency: `gopkg.in/yaml.v3 v3.0.1`.
  - Tests: 4 new standard-preset Run tests (file set, aikata.yaml
    content, gitignore content, OSS scrub) + 1 cli init test
    (`aikata.yaml` written under default preset) + 1 golden snapshot
    `testdata/golden/standard/` covering all 12 generated files.
- `aikata init --preset minimal` MVP (Task 4):
  - New package `internal/templates` — embed-backed template loader
    (`//go:embed all:data`), template helpers `now`, `joinSlash`,
    `kebab`, and `Render(path, data, clock)` with
    `missingkey=error` semantics.
  - New package `internal/scaffold` — `Options` + `Run` performing
    all-or-nothing template rendering before any filesystem write.
    `ErrTargetDirNotEmpty` sentinel for the no-`--force` path.
  - `internal/cli/init.go` — cobra `init` subcommand with flags
    `--preset`, `--name`, `--no-interactive`, `--force`, `--dry-run`,
    `--lang`. Positional name supported; `--name` wins when both.
  - `internal/cli/errors.go` — `ExitError{Code, Err}` for routing
    user-input failures (exit 2) through `cmd/aikata/main.go`.
  - `cmd/aikata/main.go` — exit-code translation via `errors.As`.
  - `internal/templates/data/presets/minimal/{README,AGENTS,SPEC}.md.tmpl`
    — 3 lightweight templates (~30 lines each) per D1.
  - `testdata/golden/minimal/` — golden snapshots for the minimal
    preset; `-update` flag on the package rewrites them from current
    output.
  - Tests: 10 unit tests in `scaffold`, 7 in `cli`, 6 in `templates`,
    plus a fresh golden-comparison test for the minimal preset.
- ARCHITECTURE.md §2 and §5.2 updated: template root is now
  `internal/templates/data/`, embedded with `//go:embed all:data`
  (D2 — keeps `..`-relative embed paths out of the build).
- OSS readiness scrub (Task 3A — pre-public-release hygiene):
  - `docs/memory/reference.md` — removed the maintainer's absolute
    local path (`/Users/...`) and replaced it with guidance to use
    `$REPO_ROOT` in shell snippets going forward. Old entry kept with
    a `(superseded ...)` marker per ADR 0004 conventions.
  - `docs/memory/project.md` — recorded the repository-visibility
    plan (private until v0.1, public at tag), the binding
    squash-merge policy, and the git-history scrub decision
    (HEAD-only, history left intact because the leaked string is a
    local path rather than a secret; revisit at Task 8).
  - GitHub repo settings — disabled merge-commit and rebase-merge,
    enabled `Automatically delete head branches`. Squash is now the
    only merge mode.
  - Cleaned up the merged `feat/phase-2-go-init` branch (local +
    remote).
- Go project skeleton (Phase 2):
  - `go.mod` (`module github.com/shigindo-inc/aikata`, `go 1.21`).
  - `cmd/aikata/main.go` — entry point that delegates to
    `internal/cli`.
  - `internal/cli/{root,doc,root_test}.go` — cobra root command with
    `--version` / `--help` and unit tests.
  - `internal/{scaffold,doctor,generate,config,presets,templates}/doc.go`
    placeholders documenting each package's responsibility.
  - `Makefile` (targets: `build`, `test`, `lint`, `install`, `run`,
    `clean`, `tidy`, `verify`).
  - `.golangci.yml` (golangci-lint v2 schema, default linters
    `errcheck` / `govet` / `ineffassign` / `revive` / `staticcheck` /
    `unused`; formatters `gofmt` / `goimports`).
  - `.github/workflows/ci.yml` — Linux + Go 1.21 CI running `go vet`,
    `go test -race`, `golangci-lint`, `go build`, and a `--version`
    smoke test.
  - Dependency added: `github.com/spf13/cobra` v1.10.2.

### Removed

- _(none)_

---

<!--
Release sections will follow this template:

## [0.1.0] - YYYY-MM-DD

### Added
### Changed
### Deprecated
### Removed
### Fixed
### Security
-->
