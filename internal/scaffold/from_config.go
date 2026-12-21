package scaffold

import "github.com/shigindo-inc/aikata/internal/config"

// OptionsFromConfig returns the render options that a saved
// `.aikata/aikata.yaml` declares. Commands that re-render an existing
// project start from it and apply their own precedence on top, so a new
// setting is mapped here only. Preset is left empty because the config
// does not record it.
//
// The pre-v2 `features.{tdd,monorepo}` keys count as well: a v1 config is
// rewritten to `components.*` only when a command saves it (ADR 0016).
func OptionsFromConfig(cfg config.AikataYaml) Options {
	return Options{
		ProjectName:   cfg.Project.Name,
		Lang:          cfg.Project.Lang,
		Stacks:        append([]string(nil), cfg.Stacks...),
		Workflows:     append([]string(nil), cfg.Workflows...),
		GitMode:       cfg.Git.Mode,
		AITools:       append([]string(nil), cfg.AITools...),
		WithMemory:    cfg.Components.Memory,
		WithUI:        cfg.Components.UI,
		WithAPI:       cfg.Components.API,
		WithTDD:       cfg.Components.TDD || cfg.Features["tdd"],
		WithChangelog: cfg.Components.Changelog,
		WithMonorepo:  cfg.Components.Monorepo || cfg.Features["monorepo"],
		WithPrompts:   cfg.Components.Prompts,
		WithModeling:  cfg.Components.Modeling,
		WithEnv:       cfg.Components.Env,
	}
}
