---
name: tidy-working-state
user-invocable: false
description: Use when `docs/tasks/current.md` in an aikata-managed repository has grown into a log — `aikata doctor` reports `current-task.too-long` or `updated.stale` for it, or the user says the working state is too long, out of date, or full of finished work. Sorts each section into keep, move to its owning document, or remove; shows the result as a diff; writes only after the user approves. Triggers on "tidy current.md", "the working state is too long", "clean up finished work in current.md", "current.md を整理して", "作業状態が長すぎる". Never moves memory entries or ADRs, and never runs unattended. For the daily context loop use track-context; for raw CLI commands use manage-docs.
---

# tidy-working-state

`docs/tasks/current.md` is the short-lived working state: what the next
session needs to resume, and nothing else. In practice it collects
finished work until it is longer than anyone reads. This skill brings it
back to that size (ADR 0062). The work is split on purpose:

- **aikata detects.** `aikata doctor --json` reports
  `current-task.too-long` (more than 200 lines) and `updated.stale`
  (`updated:` more than 30 days old) for this file (ADR 0057).
- **You judge, the user approves.** Whether a section is finished cannot
  be read from its date: a dated section can still hold open items, and an
  undated one can hold rules that still apply.

You are in an aikata-managed repository when the root has an `AGENTS.md`
and/or a `.aikata/aikata.yaml`.

## The contract (do not deviate)

1. **Propose, then write.** Show the whole plan and the resulting diff
   first. Apply only the rows the user approves.
2. **Never run unattended.** Do not schedule this skill or run it from CI.
   A scheduled job may run `aikata doctor --json` and tell the user that the
   file needs tidying; the tidying itself happens with the user.
3. **Move before you remove.** Information that is the only record of a
   fact goes to its owning document first. Remove only what is recorded
   elsewhere, and name where.
4. **Respect the owner.** If the repository names one owner for the file
   (the `track-context` rule), and that is not you, send the plan to the
   owner instead of editing.

## Step 1 — Measure

Run `aikata doctor --json` and note the `current-task.*` and
`updated.stale` issues for `docs/tasks/current.md`. Count the file's lines
and bytes. If neither issue is reported and the user did not ask, stop:
nothing needs tidying.

## Step 2 — Sort every section

Read the file and put each section (or each item, where a section mixes
them) into one row:

| Verdict | When | Evidence to quote |
|---|---|---|
| Keep | In flight now, or needed to resume: the next action, an open item, a blocker, a rule that still applies | The open checkbox, branch, PR or issue that is still open |
| Move | Finished, and the only record of something durable: a decision, a preference, a requirement | The document it belongs in: an ADR (`aikata new adr`), `docs/memory/`, `SPEC.md`, `AGENTS.md` |
| Remove | Finished, and already recorded elsewhere | The merged PR, the closed issue, the ADR, or the commit that holds it |
| Ask | You cannot tell | The question for the user |

Check open items against the branch, PR or issue they name before calling
them finished. Mark which verdicts you judged and which rest on a fact
you checked.

## Step 3 — Propose

Show the table, then the diff of `docs/tasks/current.md` and of every
document that receives a moved entry. A moved memory entry follows the
memory rules: dated, appended, pointing to its source. Give the line and
byte counts before and after.

## Step 4 — Apply what was approved

Apply the approved rows only. Set `updated:` to today. Run
`aikata doctor` and confirm the `current-task.*` and `updated.stale`
issues for the file are gone. If the user kept the file over 200 lines on
purpose, say so in the report instead of trimming further.

## Step 5 — Report

Summarize the lines and bytes before and after, each moved entry and its
new home, each removed section and where its record lives, and the
questions still open.

## What this skill never does

- Delete or rewrite a memory entry or an ADR. Memory is superseded in
  place, never pruned (ADR 0004, ADR 0039).
- Move content into an archive file. The working state is short-lived; a
  finished section is either recorded elsewhere or worth moving to its
  owning document, not kept in a second log.
- Write anything without approval, or run on a schedule.
