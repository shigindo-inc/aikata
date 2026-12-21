---
project: aikata
status: draft
version: 0.0.1
updated: 2026-12-22
audience: [human, agent]
---

# ADR 0058 — Sync options change the project

- **Status**: Accepted (2026-12-22)
- **Date**: 2026-12-22
- **Related**: ADR 0013, whose body stays immutable: this ADR supersedes its
  rule that the `sync` flags are transient, and the precedence of the
  manifest over `aikata.yaml` for the language; ADR 0048 (accepting
  conflicts), ADR 0024 (scope and stack), ADR 0028 (no new settings without
  evidence)

## Context

ADR 0013 says that `--preset`, `--lang`, `--stack`, and `--with-monorepo`
apply to one `aikata sync` run and are never written back. In fact they were
written back in part (issue #201).

- `--preset` and `--lang` went into the manifest, together with the files
  rendered with them. The next plain `sync` used them again.
- They could not be transient. `sync` writes files, and with the old settings
  in the manifest, the next run would take those files for the user's edits.
- The language had two records. `sync` and `fill` read the manifest, `enable`,
  `new`, and `generate` read `aikata.yaml`. After `sync --lang ja`,
  `enable memory` wrote English documents. A language edited in `aikata.yaml`
  had no effect on `sync`.
- `--stack` did nothing in a standard project. In a stack project it changed
  one line, which the next run changed back.

## Decision

1. `--preset`, `--lang`, and `--with-monorepo` change the project. A run that
   writes saves them, even when a file conflicts. `--dry-run` tries them
   without writing.
2. `aikata.yaml` owns the language and the stacks for every command. The
   manifest records the language of the last sync. A language edited by hand
   takes effect on the next `sync`.
3. The manifest owns the preset. When `--preset` changes it, the `stacks`
   entry of the old preset goes and the one of the new preset is added.
4. `sync` names each setting that changed since the last run.
5. `sync --stack` is removed. Edit `stacks` in `aikata.yaml`, or use
   `aikata enable stack`.
6. `--accept-conflict` takes none of these flags. The run that reported the
   conflict saved them, and the acceptance uses the language of that run.
7. `--preset minimal` and unknown languages are errors. A minimal project
   cannot be synced (ADR 0024).

`sync` changes only the affected keys in `aikata.yaml` and keeps the comments.

## Consequences

- One rule explains the flags: a run that writes changes the project.
- Scripts that pass `sync --stack`, or `--lang` with `--accept-conflict`, get
  an error.
- If the two files name different languages, the next `sync` follows
  `aikata.yaml`. It reports the change, so check `--dry-run` first.
- Files that the new settings no longer include stay on disk (ADR 0019).
- The preset still has no entry in `aikata.yaml`. `init --preset` goes away in
  v1.0, which is the time to look at that again.

## Alternatives considered

- **Allow the flags only with `--dry-run`.** One record, but changing the
  preset would need a new key in `aikata.yaml` and a migration.
- **Correct the help only.** The two language records would keep drifting.
- **Keep the old settings in the manifest.** The files just written would
  count as the user's edits, and later template updates would conflict.
- **Add a command that changes settings.** The existing flags do the job.
