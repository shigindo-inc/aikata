---
project: samplekata
status: draft
version: 0.0.1
updated: 2026-05-21
audience: [human, agent]
---

# Git Workflow

Collaboration policy for samplekata: how branches, commits, pull
requests, reviews, merges, releases, and CI gates work. This guide is the
canonical source for the detailed workflow — `AGENTS.md` only points here.

## Operating mode

This project declares `git.mode: worktree` in `.aikata/aikata.yaml`.

- Every change reaches `main` through a pull request.
- Commit only in a linked worktree. Use the main working tree for reading,
  building, and testing, not for commits.

The mode is an upper limit, not a required procedure. The modes nest:
`direct` allows everything `branch` allows, and `branch` allows everything
`worktree` allows.

The mode is a declaration. It enforces nothing and grants no permission:
branch protection, hooks, and the approvals an agent needs still apply, and
the stricter rule wins.

### Changing the mode

- Loosening the mode is the maintainer's decision. An agent may propose it.
- To switch, change the value of `mode` in `.aikata/aikata.yaml` and run
  `aikata sync`. `aikata enable workflow git` does not rewrite an existing
  guide.

Keep the block in this shape, because other tools may read it as plain text:

```yaml
git:
    mode: worktree
```

## Branching

- **GitHub Flow.** `main` is always releasable. All work happens on
  short-lived branches cut from an up-to-date `main`.
- **Branch names** follow `<type>/<short-topic>`, e.g. `feat/login-form`,
  `fix/null-deref`, `docs/readme-install`. Use the Conventional Commits
  type as the prefix; keep the topic in kebab-case.
- Delete the branch after merge. Long-lived branches are avoided; re-cut
  from `main` rather than letting a branch drift.

## Worktrees

- **One worktree, one branch, one session.** Sessions that share a working
  tree also share its `HEAD`, index, and uncommitted changes, so one
  session's commit can pick up another's work.
- Create one per branch from an up-to-date `main`:
  `git worktree add --no-track -b <type>/<short-topic> <path> origin/main`.
- A new worktree has no ignored files (installed dependencies, local
  environment files). Run the project's setup steps in it first.
- After merge, remove it with `git worktree remove <path>` and delete the
  branch.

## Commits

- **Conventional Commits.** Each commit subject is
  `<type>(<scope>)?: <summary>`. Allowed types: `feat`, `fix`, `docs`,
  `style`, `refactor`, `test`, `chore`, `perf`, `ci`, `build`.
- Subject in the imperative mood, no trailing period, ~72 chars max.
- Describe the change, not the tooling. Do not add AI / assistant
  signatures to commit messages.

## Pull requests

- **Small PRs.** Prefer one logical change per PR; split unrelated work.
  A reviewer should be able to read the whole diff in one sitting.
- Every change lands through a PR; do not push directly to `main`.
- The PR description states what changed and why, and links any related
  issue or ADR.
- **Squash-only merge.** A PR merges as a single squashed commit whose
  subject follows Conventional Commits, keeping `main` history linear and
  one-commit-per-change.
- **Check the PR before you delete its branch.** `git branch --merged` does
  not list squash-merged branches. Delete the branch only if the PR is merged
  and the branch has no commits that the PR did not include.

## Review and merge

- At least one approving review before merge. Where the project allows it,
  a trusted committer may self-merge once CI is green.
- All required CI checks must pass before merge — see below.
- Resolve review threads before merging; never merge over an unresolved
  blocking comment.

## Releases

- **SemVer tags.** Releases are tagged `vMAJOR.MINOR.PATCH`
  (e.g. `v1.4.0`): MAJOR for breaking changes, MINOR for
  backward-compatible features, PATCH for fixes.
- Tag from `main` at a commit where CI is green.
- Where a project ships mobile apps or needs to stabilise a release, cut a
  short-lived `release/<version>` branch for final fixes and tag from
  there. Urgent production fixes use a `hotfix/<topic>` branch merged back
  to `main`.

## CI gates

- Required checks (build, lint, tests, and any project-specific gates)
  must be green before a PR can merge. Treat a red gate as a blocker, not
  a suggestion.
- Keep `main` green: if a merge breaks CI, fixing or reverting it takes
  priority over new work.
