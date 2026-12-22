---
project: aikata
status: draft
version: 0.12.0
updated: 2026-12-21
audience: [human, agent]
---

# aikata — Claude Code Plugin

This directory holds the Claude Code plugin. It bundles **seven** skills.
`/aikata:manage-docs`, `/aikata:refresh-docs`, and
`/aikata:migrate-structure` appear in the `/` menu. `track-context`,
`model-feature`, `adr-inventory`, and `tidy-working-state` are
`user-invocable: false` and load
automatically when relevant. The plugin has no commands, because a command
hides a skill of the same name (ADR 0055).

## What ships in this plugin

| Component | Source | Purpose |
|---|---|---|
| `.claude-plugin/plugin.json` | — | Plugin manifest (metadata only; skills auto-discover) |
| `skills/manage-docs/SKILL.md` | mirrors `dist/universal-skill/manage-docs/SKILL.md` | "When and how to call the aikata CLI" |
| `skills/track-context/SKILL.md` | mirrors `dist/universal-skill/track-context/SKILL.md` | "Operating loop inside an aikata repo" |
| `skills/refresh-docs/SKILL.md` | mirrors `dist/universal-skill/refresh-docs/SKILL.md` | "Bring the repo's docs up to the latest aikata" |
| `skills/migrate-structure/SKILL.md` | mirrors `dist/universal-skill/migrate-structure/SKILL.md` | "Relocate off-structure docs into the recommended layout" |
| `skills/model-feature/SKILL.md` | mirrors `dist/universal-skill/model-feature/SKILL.md` | "Design one feature, from use case to hand-off" |
| `skills/adr-inventory/SKILL.md` | mirrors `dist/universal-skill/adr-inventory/SKILL.md` | "Take stock of the ADRs that still apply" |
| `skills/tidy-working-state/SKILL.md` | mirrors `dist/universal-skill/tidy-working-state/SKILL.md` | "Bring an overgrown current.md back to what the next session needs" |

Skills are auto-discovered from the `skills/<name>/SKILL.md` directories;
the manifest carries only metadata (`claude plugin validate` passes).

## Install

Install from the repo's self-hosted marketplace (the root
`.claude-plugin/marketplace.json` makes this repo a valid source):

```text
/plugin marketplace add shigindo-inc/aikata
/plugin install aikata@aikata
```

Or from a local checkout:

```bash
mkdir -p ~/.claude/plugins/aikata
cp -r dist/claude-code/plugin/* dist/claude-code/plugin/.claude-plugin ~/.claude/plugins/aikata/
```

Inspect the unpacked tree (no autoexec) before enabling. To update an
existing install: `/plugin marketplace update aikata` then reinstall.

Copying does not delete files. If a copied install from v0.17.0 or older
is there, remove its commands, which would keep hiding the skills:
`rm -r ~/.claude/plugins/aikata/commands`.

## Marketplace listing (deferred)

Publishing to the upstream Claude Code plugin marketplace is gated on the
upstream review flow (ADR 0032 D1). The self-hosted marketplace install
above is the supported path today.

## Relationship to the standalone skills

The standalone skills under `dist/claude-code/skill/` are the same six
skills without the plugin around them. Both forms ship byte-identical
content from the canonical sources at `dist/universal-skill/<skill>/SKILL.md`
(`internal/repolint/distribution_test.go` asserts this); do not edit the
plugin copies directly. See ADR 0040, ADR 0041, and ADR 0055 for the copy
boundary, the directory-skill layout, and the entry points.

## Versioning

`plugin.json`'s `version` tracks the aikata release that shipped the plugin
and stays in lockstep with the marketplace manifests.
