---
project: aikata
status: draft
version: 0.0.1
updated: 2026-12-21
audience: [human, agent]
---

# ADR 0056 — Keep lines added inside the managed block

- **Status**: Accepted (2026-12-21)
- **Date**: 2026-12-21
- **Related**: ADR 0018 (the managed block) and ADR 0038 (one block for
  init and sync), whose bodies stay immutable: this ADR supersedes the rule
  in ADR 0018 that a refresh replaces everything between the markers, and
  ADR 0038 D4, that the manifest hash is not consulted; ADR 0003
  (Do-No-Harm)

## Context

aikata writes its `.gitignore` entries between two marker lines and keeps
what stands outside them. `aikata sync`, `aikata fill`, and
`aikata init --force` replaced everything inside, and named none of the
lines they removed.

People and agents do add lines inside the block, because the markers are
easy to miss. A real project lost four credential patterns that way, and the
files they covered became committable (issue #203).

The template also told users to remove lines from the block to commit the
generated files. The next refresh put them back.

## Decision

1. When a refresh finds lines inside the block that the new block does not
   contain, it writes them directly below the block, in their order.
2. The command names the moved lines. `aikata sync --dry-run` does too.
3. If the block body still has the hash in `.aikata/manifest.yaml`, nobody
   edited it. aikata then replaces the block and moves nothing, so a line
   that the template dropped goes away.
4. `internal/managed.ApplyBlock` holds this rule for all three commands.
5. The template no longer suggests removing lines. To commit a generated
   file, add a line such as `!CLAUDE.md` below the block.

Blank lines are not moved. A CRLF checkout counts as unedited.

## Consequences

- No line that a user added is lost. After one move the block equals the
  template, so later runs change nothing.
- A moved pattern now follows the template's lines, so it wins over them.
- aikata cannot tell a user's line from a dropped template line in an edited
  block. It keeps both. This release changes two comment lines of the
  template, so an edited block also moves the old comment.
- A line removed from the block still comes back.
- `aikata fill` now records the block it refreshed. It used to keep the old
  hash, which would make an unedited block look edited.

## Alternatives considered

- **Report a conflict and stop.** As safe, but someone has to move the lines
  by hand before any update of the file, and ADR 0038 chose that
  `.gitignore` never conflicts.
- **Leave the lines inside the block.** The block would have two owners, and
  every run would have to report them.
- **Remove the lines and warn.** The patterns are still lost, and a warning
  is easy to miss in an agent's run.
