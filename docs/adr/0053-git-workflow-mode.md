---
project: aikata
status: draft
version: 0.0.1
updated: 2026-12-21
audience: [human, agent]
---

# ADR 0053 — Git workflow mode

- **Status**: Accepted (2026-12-21)
- **Date**: 2026-12-21
- **Related**: ADR 0026 (workflow guides; this ADR adds a setting to its
  git guide), ADR 0003 (Do-No-Harm Policy), ADR 0014 (what the manifest
  records; its body stays immutable, and this ADR supersedes its edge case
  "`aikata add` overwriting a manifest entry"), ADR 0016
  (`.aikata/aikata.yaml` schema v2), ADR 0025 (how sync treats edited
  files)

## Context

The git guide from ADR 0026 describes one way of working: every change
goes through a pull request. It does not mention linked worktrees. That
fits a project with one session at a time and reviewed changes. It does
not fit a proof of concept that pushes to `main`, or a repository where
several agent sessions run at once and must not share a working tree.

A project cannot record which of these it follows. It can only edit the
guide by hand, and later template updates then conflict with that edit. A
key added by hand to `.aikata/aikata.yaml` does not work either: aikata
drops keys it does not know the next time it saves the file.

## Decision

1. `.aikata/aikata.yaml` gains an optional block. The schema version stays
   at 2.

   ```yaml
   git:
       mode: branch
   ```

   | Mode | Push to the base branch | Commits in the main working tree | Suits |
   |---|---|---|---|
   | `direct` | allowed | allowed | proof of concept |
   | `branch` | no, use a PR | on a feature branch | one session, reviewed changes |
   | `worktree` | no, use a PR | no | parallel sessions, or a published project |

   A mode is the most that is allowed. The modes nest: a `direct` project
   may still use pull requests and worktrees.
2. `aikata enable workflow git --mode <mode>` records the first choice.
   Without `--mode` it records `branch`, which means what the guide already
   said. The value is always written when enable registers the workflow or
   writes the guide.
3. To change the mode later, edit `git.mode` and run `aikata sync`. When
   the guide already exists, `--mode` is an error that shows the block to
   write, because enable never rewrites an existing guide.
4. The guide renders only the rules of the declared mode, and says when to
   change it: leave `direct` once anyone other than testers uses the
   project, and move to `worktree` once parallel sessions are routine.
5. Loading the config fails on an unknown mode, on a `git:` block without
   a mode, and on a `git:` block when `workflows` does not list `git`.
6. The mode is a declaration. aikata does not enforce it, and it grants no
   permission. The guide says so.
7. The saved form of the block (four-space indent, no quotes, directly
   after `workflows`) is stable, so that hooks without a YAML parser can
   read it. A test pins it. aikata itself accepts any valid YAML spelling.
8. An absent block means no mode is declared. The guide then renders
   exactly as before this ADR, so existing projects see no sync diff.

`enable` and `fill` no longer replace the manifest entry of a file that is
already recorded, unless the file on disk is the new rendering. This
supersedes the edge case "`aikata add` overwriting a manifest entry" in ADR
0014, which moved the entry to the latest template even though the file
still held the older one. With the old rule, running either command
between editing `git.mode` and `aikata sync` would record the new rendering
as the ancestor, and sync would keep the old guide as a user edit. The rule
applies to every file they record, because a template update was lost the
same way.

## Consequences

- Hooks and agents can read a repository's mode from one place.
- Because anyone who can edit the repository can edit the declaration, a
  tool that uses it to decide permissions should only let it tighten them.
- aikata v0.17.0 and earlier do not know the key and drop the block when
  they save the file. The guide then no longer matches the config until
  the block is restored.
- A file with local edits and a pending template change now conflicts in
  `aikata sync` even after `enable` or `fill`. Before, those commands made
  sync drop the change silently.
- A guide with local edits conflicts when the mode changes, as with any
  other template change (ADR 0025).
- Merging into a branch other than `main`, such as a release integration
  branch, is not a mode. It does not change what is allowed. Such projects
  edit the guide.

## Alternatives Considered

- **Keep the mode in the guide's frontmatter.** Sync renders from
  `.aikata/aikata.yaml`, so it would reset the mode to the default.
- **One `workflows` entry per mode** (`git-direct`, `git-worktree`). The
  list would allow two modes at once.
- **Write `branch` into existing projects.** Every project with the guide
  would get a diff and a declaration that nobody chose.
- **Let `--mode` rewrite an existing guide.** Enable would overwrite user
  edits, and there would be two ways to change the mode.

## Verification

- Golden tests for the guide in each mode and without one, in English and
  Japanese.
- Config tests for the saved form, each rejected input, and every load
  path, including the v1 migration.
- A test that enabling another capability keeps the block.
- Sync tests for changing the mode, changing it with an edited guide,
  running enable or fill before sync, and an undeclared project having no diff.
