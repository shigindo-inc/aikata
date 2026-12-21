package sync

import (
	"strings"

	"github.com/shigindo-inc/aikata/internal/config"
	"github.com/shigindo-inc/aikata/internal/scaffold"
)

// derivePlan returns the options sync should re-render the project with.
// cfg already carries the requested change.
//
//   - Lang and stacks come from `.aikata/aikata.yaml`, as in every other
//     command (ADR 0058).
//   - The preset comes from change, then from the manifest, because
//     aikata.yaml does not record it, and then defaults to standard.
//   - A component is on when either file shows it: the manifest knows which
//     files exist, aikata.yaml what the user wants (ADR 0013). Only an
//     explicit change of monorepo overrules the manifest.
func derivePlan(ancestor config.Manifest, cfg config.AikataYaml, change ScopeChange) scaffold.Options {
	plan := scaffold.OptionsFromConfig(cfg)
	inferFlags(ancestor, &plan)
	if plan.Lang == "" {
		plan.Lang = "en"
	}
	plan.Preset = ancestor.Preset
	if change.Preset != nil {
		plan.Preset = *change.Preset
	}
	if plan.Preset == "" {
		plan.Preset = "standard"
	}
	if change.WithMonorepo != nil {
		plan.WithMonorepo = *change.WithMonorepo
	}
	return plan
}

// inferFlags turns on the `--with-*` options in plan that the manifest's
// recorded file paths show the user originally passed. Detection rules are
// kept narrow: every path that sets a flag is written by exactly one
// component's renderer, so a false positive is unlikely.
//
// Two flags own more than one path. monorepo matches either the
// `docs/monorepo.md` explainer or any `apps/...` entry; modeling
// matches either half of its document pair, so a project that has
// hand-deleted one of the two still re-renders the other.
func inferFlags(m config.Manifest, plan *scaffold.Options) {
	for _, file := range m.Files {
		switch {
		case strings.HasPrefix(file.Path, "docs/memory/"):
			plan.WithMemory = true
		case file.Path == "UI.md":
			plan.WithUI = true
		case file.Path == "API.md":
			plan.WithAPI = true
		case file.Path == "docs/testing.md":
			plan.WithTDD = true
		case file.Path == "CHANGELOG.md":
			plan.WithChangelog = true
		case file.Path == "docs/monorepo.md", strings.HasPrefix(file.Path, "apps/"):
			plan.WithMonorepo = true
		case file.Path == "docs/prompts.md":
			plan.WithPrompts = true
		case file.Path == "docs/usecases.md", file.Path == "docs/domain.md":
			plan.WithModeling = true
		case file.Path == ".env.example":
			plan.WithEnv = true
		}
	}
}
