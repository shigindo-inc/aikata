---
project: aikata
status: draft
version: 0.0.1
updated: 2026-12-22
audience: [human, agent]
---

# ADR 0062 — Tidy the working state with a skill

- **Status**: Accepted (2026-12-22)
- **Date**: 2026-12-22
- **Related**: ADR 0004 and 0039 (memory is never pruned), ADR 0045 (no
  retention metadata or runtime compaction), ADR 0046 D2 and D5 (the CLI
  observes; no unattended reorganization), ADR 0052 (the CLI reports facts,
  a skill judges), ADR 0057 (`doctor` warns about the working state), and
  Q-CONTEXT-01 in `docs/decisions/open-questions.md`, whose re-open trigger
  this ADR answers.

## Context

ADR 0057 made `doctor` warn when `docs/tasks/current.md` has more than 200
lines or was not updated for 30 days. A warning says the file is too long;
it does not make it shorter. In the downstream repositories on the
maintainer's machine, measured on 2026-12-22:

| Repository | `current.md` |
|---|---|
| A | 584 lines, 101 KB |
| B | 391 lines, 41 KB |
| C | 237 lines, 14 KB |
| D | 202 lines, 49 KB |

Repository A loads this file at the start of every session. Most of it is
reports of finished work, kept as dated sections. It was trimmed by hand
in August and grew back. Its `AGENTS.md` already names one writer for the
file and tells pull requests not to edit it, because edits from parallel
sessions became routine merge conflicts.

Memory files did not show the same problem: the largest was 11 KB, and no
dated entry was older than a year. Their problem is that old entries are
not reviewed, which is a different job.

Q-CONTEXT-01 asked what would re-open compaction tooling: "a repo's
first-read context exceeds the context budget again and the release ritual
no longer keeps it lean by hand". Repository A meets it.

## Decision

1. **A skill, `tidy-working-state`, does the tidying.** It sorts each
   section of `docs/tasks/current.md` into keep, move to its owning
   document, remove (already recorded elsewhere), or ask. It shows the plan
   and the diff, and writes only what the user approves.
2. **The CLI only detects.** `doctor` keeps the ADR 0057 checks. No command
   moves or deletes sections. Whether a section is finished cannot be read
   from its date: in repository A, open items and rules that still apply sit
   between dated reports of finished work.
3. **`track-context` hands over.** At the start of work, when `doctor`
   reports `current-task.too-long` or `updated.stale` for the file, it sends
   the agent to `tidy-working-state`. Without such a trigger the skill would
   run only when someone remembers it.
4. **Scheduled runs only notify.** A scheduled job may run
   `aikata doctor --json` and tell the user. It does not tidy: that needs an
   approval, and an unattended edit would also break the one-writer rule
   that repositories like A rely on.
5. **No archive.** A finished section is moved to the document that owns
   its durable part, or removed when it is already recorded (a merged PR,
   an ADR, a commit). It is not moved to a second log.
6. **Memory is out of scope.** The skill never edits memory entries except
   to append a moved one. Reviewing old memory entries stays with the
   memory rules (ADR 0004).

## Consequences

- A repository can bring the file back under 200 lines in one approved
  pass, and is reminded when it grows again.
- The result depends on the agent's judgment and needs the user's review
  each time. That is the cost of not deleting live information by date.
- One more skill to ship. Its copies are checked like the others
  (ADR 0041).

## Alternatives considered

- **A CLI command that moves dated sections to an archive.** Rejected:
  a date does not say a section is finished, an archive keeps a log that
  nobody reads, and ADR 0046 D2 keeps the CLI from changing user files on
  its own judgment.
- **A scheduled agent that opens a pull request.** Rejected: it needs
  credentials and model costs that aikata would have to ship for, and it
  conflicts with repositories where pull requests must not edit the file.
- **Only document the procedure.** Rejected: repository A had the rule and
  a manual trim, and the file grew back. Each repository would also write
  its own procedure.
- **Item-level checks for memory files (a 365-day rule, links to sources).**
  Deferred: no dated entry is older than a year yet, and the superseded
  mark is written in more than one way. Settle the format first.
