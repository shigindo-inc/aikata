---
project: aikata
status: draft
version: 0.0.1
updated: 2026-12-22
audience: [human, agent]
---

# ADR 0059 — List every instruction file Claude Code loads

- **Status**: Accepted (2026-12-22)
- **Date**: 2026-12-22
- **Related**: ADR 0051 (effective context check; this record extends its
  Claude Code rows), ADR 0002 (`AGENTS.md` is canonical)

## Context

`aikata doctor --context` listed `CLAUDE.md` and `CLAUDE.local.md` for Claude
Code, and named the other files in a "not listed" note (issue #174). So the
total was too low in projects that use `.claude/rules/`, and the list was
empty in projects that have only `AGENTS.md`.

The gap also hid a real problem. Claude Code reads `AGENTS.md` directly only
when no `CLAUDE.md`, `.claude/CLAUDE.md`, or `CLAUDE.local.md` applies. One
personal `CLAUDE.local.md`, or a `CLAUDE.md` in a parent directory, is enough
to stop it, and nothing tells the user.

ADR 0051 asked for a measurement before new rows. These were measured on
2026-12-22 with Claude Code 2.1.353, in throwaway directories without user
settings. The `InstructionsLoaded` hook gave the files, and the text of the
first request gave their order.

- In each directory: `CLAUDE.md`, `.claude/CLAUDE.md`, rules,
  `CLAUDE.local.md`. Parent directories come first.
- With direct reading: rules, `AGENTS.md`, `.claude/AGENTS.md`. In a linked
  worktree the rules came after `AGENTS.md`.
- A linked worktree does not load the main checkout's rules, and the main
  checkout's `CLAUDE.md` does not stop direct reading there.
- A `CLAUDE.md` that holds only whitespace or HTML comments does not stop
  direct reading.
- Rules load at any depth, in no fixed order. A rule waits for matching files
  when `paths` holds a pattern other than `**`.
- A rule whose frontmatter is not valid YAML but has a `paths` line did not
  load at session start. The vendor page says that it does.

Not measured: rules in directories above the working directory that are
symlinks, and the other values of the Project instructions setting.

## Decision

1. The Claude Code list includes `.claude/CLAUDE.md`, the rules that load at
   session start, and, when Claude Code reads them directly, `AGENTS.md` and
   `.claude/AGENTS.md`. The order is the measured one. Rules in one directory
   are sorted by name.
2. `context.agents-not-loaded` (warning) reports an `AGENTS.md` in the
   repository that Claude Code skips. It is a warning for the same reason as
   Codex input over its limit: rules are dropped without notice. An
   `AGENTS.md` whose text a loaded file already carries is not reported.
3. The report assumes the default Project instructions setting. That setting
   is in user-level files, which aikata does not read (ADR 0051).

## Consequences

- `--context --strict` can now fail in a project where Claude Code ignores
  `AGENTS.md`. `aikata generate` writes the `CLAUDE.md` that fixes it.
- Users who changed the Project instructions setting can get a warning that
  does not apply to them. The message names the setting.
- The rows follow one Claude Code version. A later version can change them.

## Alternatives Considered

- Report the skipped `AGENTS.md` as info. Then `--strict` in CI would not
  catch it, although the project's rules are missing from the session.
- Read the Project instructions setting. It is in `~/.claude/settings.json`,
  and ADR 0051 keeps user-level files out of scope.
