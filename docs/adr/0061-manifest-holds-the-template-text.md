---
project: aikata
status: draft
version: 0.0.1
updated: 2026-12-22
audience: [human, agent]
---

# ADR 0061 — The manifest holds the template text

- **Status**: Accepted (2026-12-22)
- **Date**: 2026-12-22
- **Related**: ADR 0011, 0014, 0048, and 0054, whose bodies stay immutable.
  This ADR supersedes the hash per file and the whole-file conflict of
  ADR 0011 D4, and decisions 1 to 4 of ADR 0054. ADR 0025 (which text is the
  ancestor), ADR 0038 and 0056 (`.gitignore`)

## Context

`aikata sync` merges three versions of a file: what the template was, what
the project has now, and what the template is now. The manifest held only a
hash of the first one. A hash can tell that two texts differ, but not where.
So when the user and the template had both changed a file, `sync` marked the
whole file as one conflict and showed no ancestor.

ADR 0011 put off a merge by line until there was evidence for it. On copies
of 18 projects that use aikata:

- 17 of them had conflicts, 64 files in total.
- The next small template change, one new paragraph in `AGENTS.md`, would
  again conflict in 18 files, and put 5,126 lines between markers.

The hash had a second cost. To tell a date from a template change, ADR 0054
renders the templates for every day since May 2026 until the hash matches, on
each run that finds an edited file.

## Decision

1. The manifest holds the text of each template as the project last received
   it, and the UTC date it was rendered on. It holds no hash.
2. `sync` renders the current template as of the recorded date and compares it
   with the recorded text. The date never counts as a change.
3. When both sides changed, `sync` merges them line by line. Changes to
   different lines are combined, and the file gets the new status `merged`.
   Only lines that both sides changed get conflict markers, with the ancestor
   shown.
4. A file without a recorded text still conflicts as a whole.
5. The manifest version goes from 1 to 2, and `files` changes from a list to a
   map. An older aikata stops with a parse error. With a list, it would read
   the file and write it back without the text.
6. `sync` converts a version 1 manifest on its first run. It recovers a text
   from the file on disk or from an earlier rendering, whichever matches the
   hash. A file that was edited and whose template also changed matches
   neither. It conflicts as a whole once, as before, and is recorded when its
   resolution is accepted.
7. `enable` and `fill` stop on a version 1 manifest before they write
   anything, and name the command that converts it. `sync --reseed` converts
   it without touching the documents.
8. `--accept-conflict` accepts any file without markers whose template
   changed. That includes a file with the old template text, because keeping
   the old text is a resolution too.

The code that reads version 1 goes away at v1.0 (issue #220).

## Consequences

- On the same 18 copies, the template change above now merges on its own in
  4 of the 18 files. In the other 14, the user had rewritten the place of the
  new paragraph. Each has one conflict of about 16 lines. The lines between
  markers went from 5,126 to 223.
- The first run after the update has the same conflicts as before, because
  the old text of those files is lost.
- The manifest grows from about 1 KB to between 15 and 40 KB. It changes only
  when a template does.
- Everyone who runs `sync`, `enable`, or `fill` in a project needs the new
  version once one person has converted it.
- A clean merge is about lines, not about meaning. Review the diff of a file
  reported as `merged`.
- Two branches that both run `sync` can conflict in the manifest. Take either
  side and run `sync` again.

## Alternatives considered

- **Keep a copy of each template in `.aikata/base/`.** An older aikata could
  still read the manifest. But the same fact would live in two places, and
  every command would have to handle a copy that is missing or does not match
  its hash.
- **Compare the file with the template, without an ancestor.** No new format,
  but `sync` could not tell the user's edits from template changes. The same
  projects had about 10 conflicts per file.
- **Ship all past templates and rebuild the ancestor.** The rendering code
  would have to reproduce the output of every past release forever.
- **Leave it.** `sync.own` avoids the conflicts, but it also stops the
  updates.
- **Call `git merge-file`.** A project may be a plain folder, and git may not
  be installed. The tests compare the merge with git's.
