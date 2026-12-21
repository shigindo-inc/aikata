---
project: aikata
status: draft
version: 0.0.1
updated: 2026-12-21
audience: [human, agent]
---

# ADR 0055 — Skills are the plugin's entry points

- **Status**: Accepted (2026-12-21)
- **Date**: 2026-12-21
- **Related**: ADR 0043 (command wrappers; its body stays immutable, and
  this ADR supersedes D2 and D3), ADR 0046 (added the third wrapper), ADR
  0047 D4 and ADR 0052 (skills without a command), ADR 0040 (one canonical
  file per skill)

## Context

ADR 0043 put a thin slash command in front of three skills of the Claude
Code plugin. Each command had the name of its skill and told the model to
invoke that skill. The skills were `user-invocable: false`, so that the `/`
menu listed each name once. D3 assumed that the model's Skill tool call
still reached the skill.

It does not. When a command and a skill of a plugin share a name, Claude
Code resolves `aikata:<name>` to the command, for a typed `/aikata:<name>`
and for a Skill tool call alike. The model received the wrapper text again,
and the instructions in `SKILL.md` never loaded. All four recorded calls
from real sessions ended that way. Inspecting the requests that Claude Code
2.1.353 sends confirmed it.

## Decision

1. The plugin ships no commands. The three wrappers are removed.
2. `manage-docs`, `refresh-docs`, and `migrate-structure` drop
   `user-invocable: false`. The skill is the entry point, under the same
   name: `/aikata:manage-docs`, `/aikata:refresh-docs`,
   `/aikata:migrate-structure`.
3. `track-context`, `model-feature`, and `adr-inventory` keep
   `user-invocable: false`. They fire when their description matches.
4. A command must not share a name with a skill. A test enforces it.

## Consequences

- The skill's instructions load however it is started, and arguments still
  reach it.
- The names users type do not change.
- One canonical file per skill still serves every platform. The standalone
  and universal installs gain direct `/` invocation for the three skills,
  which ADR 0043 had given up.
- The `/` menu shows the skill's description, which is longer than the
  wrapper's.

## Alternatives Considered

- **Rename the commands.** The skill would load, but the names users type
  would change, and a file that only points at another would remain.
- **Have the wrapper tell the model to read `SKILL.md`.** The command would
  still hide the skill and its description, and loading would depend on the
  model reading a file.

## Verification

With Claude Code 2.1.353 and a local stand-in for the API, the request
after `/aikata:manage-docs <args>` and after a Skill tool call was compared:

| Plugin | `SKILL.md` body | Wrapper text | Arguments |
|---|---|---|---|
| v0.17.0 layout, both ways | missing | present | present |
| This change, both ways | present | absent | present |
