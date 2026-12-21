---
project: aikata
status: draft
version: 0.0.1
updated: 2026-12-21
audience: [human, agent]
---

# ADR 0054 — Sync ignores the render date

- **Status**: Accepted (2026-12-21)
- **Date**: 2026-12-21
- **Related**: ADR 0011 (`aikata sync` design; its body stays immutable,
  and this ADR supersedes the sentence in D4 that a conflicted run leaves
  the manifest stale), ADR 0025 (the manifest records the upstream
  rendering), ADR 0048 (accepting a resolution per file)

## Context

Most templates print the day they are rendered, as `updated:` in the
frontmatter. The manifest stores one SHA-256 per file, over the whole
rendering. On any later day the rendering has a different hash, so sync
concluded that every such template had changed:

- a file with local edits conflicted, although there was nothing to merge;
- a file without edits was rewritten only to move its date.

A second rule spread the conflicts. Sync regenerated the manifest only when
no file conflicted. After a run with one conflict, files it had just
updated kept their old entry. On the next day, or at the next template
change, they conflicted too, although nobody had edited them.

## Decision

1. A template counts as unchanged when rendering it with the date of some
   earlier day reproduces the hash in the manifest. Sync then uses that
   earlier rendering as the upstream side.
2. Sync finds the day by rendering back from today, to the day before the
   first release that wrote a manifest. It stops as soon as every entry is
   matched. An entry that no day matches belongs to a template that did
   change, and is compared with today's rendering as before.
3. The manifest format does not change.
4. Sync records every file that did not conflict, even when others did. A
   conflicted file keeps its old entry, or stays without one, until its
   resolution is accepted (ADR 0048).

## Consequences

- An edited file conflicts only when its template changed.
- An unedited file keeps its `updated:` date until its template changes.
  The date then says when the content last changed.
- Projects created by earlier versions benefit without a migration, and
  older binaries can still read and write the manifest.
- When a template did change, sync renders every day since the first
  manifest. With every component enabled, 575 days take about 0.4 seconds,
  and each further year adds about 0.25 seconds.
- `--reseed` and `--rebaseline` still record today's rendering.

## Alternatives Considered

- **Store the render date per file in the manifest.** The check needs no
  search, but existing manifests have no date, so upgrading them needs the
  same search. An older binary drops the field when it saves.
- **Hash the content with dates removed.** Existing hashes cannot be
  converted, an older binary would misread the new ones, and an edit that
  touches only a date would no longer count as an edit.
- **Use the `updated:` date of the file on disk.** It fails for a file
  whose date was moved along with the edit.

## Verification

- Sync on later days leaves edited files, unedited files, and the manifest
  untouched when no template changed, including an edit that moved
  `updated:`.
- A changed template still updates an unedited file with the current date
  and conflicts with an edited one.
- After a run with a conflict, the updated files are unchanged on the next
  day, the conflicted file keeps its entry, and an accepted resolution
  survives later days.
