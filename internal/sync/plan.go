package sync

import (
	"strings"

	"github.com/shigindo-inc/aikata/internal/config"
	"github.com/shigindo-inc/aikata/internal/scaffold"
)

// overrides carries one-off CLI scope overrides into derivePlan. Each
// pointer field is nil when the user did not pass the matching CLI
// flag. Per ADR 0013, overrides have the highest priority in the
// scope-derivation hierarchy (CLI > manifest > aikata.yaml > defaults)
// and are intentionally **not** written back to either config or the
// manifest — they are a transient lens over one sync invocation.
type overrides struct {
	Preset       *string
	Lang         *string
	Stacks       *[]string
	WithMonorepo *bool
}

// derivePlan returns the options sync should re-render the project with.
// The hierarchy is:
//
//  1. CLI overrides (sticky for one invocation only).
//  2. The manifest (init-time + post-init `aikata add` history, per
//     ADR 0014).
//  3. `.aikata/aikata.yaml` preferences ([scaffold.OptionsFromConfig]).
//  4. Defaults (preset=standard, lang=en).
//
// In manifest-present mode the manifest is the primary source for
// preset / lang, and the component flags are the union of both sources:
// the manifest records "files that exist", aikata.yaml records the
// user's intent, and both signals together cover post-init opt-ins the
// manifest may not have grown yet (especially for legacy projects).
//
// In rebaseline mode (manifest absent) the manifest contributes
// nothing and aikata.yaml plus defaults carry the load. Per ADR 0011
// D4, rebaseline writes a manifest using the **upstream rendering**
// as the ancestor, so honouring aikata.yaml here is how the user's
// preferences make it into that initial render.
func derivePlan(ancestor config.Manifest, cfg config.AikataYaml, manifestPresent bool, ov overrides) scaffold.Options {
	plan := scaffold.OptionsFromConfig(cfg)
	if manifestPresent {
		plan.Preset = ancestor.Preset
		plan.Lang = ancestor.Lang
		inferFlags(ancestor, &plan)
	} else {
		plan.Preset = "standard"
		if plan.Lang == "" {
			plan.Lang = "en"
		}
	}

	// nil-checked so absent flags don't clear the values derived above.
	if ov.Preset != nil {
		plan.Preset = *ov.Preset
	}
	if ov.Lang != nil {
		plan.Lang = *ov.Lang
	}
	if ov.Stacks != nil {
		plan.Stacks = append([]string(nil), (*ov.Stacks)...)
	}
	if ov.WithMonorepo != nil {
		plan.WithMonorepo = *ov.WithMonorepo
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
