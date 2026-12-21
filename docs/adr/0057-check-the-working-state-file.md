---
project: aikata
status: draft
version: 0.0.1
updated: 2026-12-22
audience: [human, agent]
---

# ADR 0057 — Check the working state file

- **Status**: Accepted (2026-12-22)
- **Date**: 2026-12-22
- **Related**: ADR 0028 (no new settings without evidence), ADR 0033
  (doctor scope), ADR 0049 (doctor reports what needs action), ADR 0040
  (track-context)

## Context

`docs/tasks/current.md` holds the state that the next session needs to
resume. Two projects that use aikata found the same problems (issues #156
and #184).

- The file turns into a log. One project cut it down, and three weeks later
  it had 526 lines. The other one reached 584 lines.
- The summary at its top goes stale and sends the reader to finished work.
  `doctor` said nothing, because it only reports dates older than a year.
- `AGENTS.md` told every session to update the file. With several sessions,
  it became a regular source of merge conflicts.

## Decision

1. `doctor` warns when `updated:` in `docs/tasks/current.md` is more than 30
   days old, and when the file has more than 200 lines. Neither fails the
   run.
2. The limits are fixed. A project that does not want them can list the file
   under `doctor.exclude`, or delete it.
3. The templates and the `track-context` skill say that one person or agent
   owns the file. In solo work that is the author, so nothing changes. Others
   send their updates to the owner.
4. The templates no longer send open questions to this file. They go to the
   maintainer.

## Consequences

- `doctor` still cannot tell whether the text is true. Age and length only
  show that someone should look.
- A project that pauses for a month gets the warning when work resumes, which
  is when a stale summary does the most harm.
- `doctor.exclude` also turns off the frontmatter checks for the file.
- The rule change reaches existing projects through `aikata sync`. A project
  that edited `AGENTS.md` gets a conflict to resolve there.

## Alternatives considered

- **Compare the date with the last commit.** Closer to the problem, but
  `doctor` does not read git, and a busy repository would warn every day.
- **Make the limits configurable.** No project has needed other values yet.
- **Give each session its own file.** It removes the conflicts, but then no
  single place says what is in flight.
