package sync

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/shigindo-inc/aikata/internal/components"
	"github.com/shigindo-inc/aikata/internal/config"
	"github.com/shigindo-inc/aikata/internal/scaffold"
)

// ScopeChange is a change of project settings requested on the command
// line. A nil field keeps the setting. Sync saves the change (ADR 0058).
type ScopeChange struct {
	Preset       *string
	Lang         *string
	WithMonorepo *bool
}

func (c ScopeChange) isZero() bool { return c == ScopeChange{} }

func (c ScopeChange) validate() error {
	// A minimal project has no config and cannot be synced (ADR 0024).
	presets := append([]string{"standard"}, components.Stacks()...)
	if c.Preset != nil && !slices.Contains(presets, *c.Preset) {
		return fmt.Errorf("--preset %q is not supported (expected %s)", *c.Preset, strings.Join(presets, " | "))
	}
	if c.Lang != nil && *c.Lang != "en" && *c.Lang != "ja" {
		return fmt.Errorf("--lang %q is not supported (expected en | ja)", *c.Lang)
	}
	return nil
}

// validateOptions rejects flag combinations before anything is written.
func validateOptions(opts Options) error {
	if opts.Root == "" {
		return errors.New("sync: Root is required")
	}
	if len(opts.AcceptConflicts) > 0 {
		if opts.Reseed || opts.Rebaseline {
			return errors.New("--accept-conflict cannot be combined with --reseed or --rebaseline")
		}
		if !opts.Scope.isZero() {
			return errors.New("--accept-conflict cannot be combined with --preset, --lang, or --with-monorepo; " +
				"the run that reported the conflict already saved them")
		}
	}
	return opts.Scope.validate()
}

// apply returns cfg with the change. A stack preset and its stacks entry
// move together, as `aikata init` writes them; stacks from
// `aikata enable stack` stay.
func (c ScopeChange) apply(cfg config.AikataYaml, oldPreset string) config.AikataYaml {
	if c.Lang != nil {
		cfg.Project.Lang = *c.Lang
	}
	if c.WithMonorepo != nil {
		cfg.Components.Monorepo = *c.WithMonorepo
		delete(cfg.Features, "monorepo")
	}
	if c.Preset != nil && *c.Preset != oldPreset {
		stacks := slices.DeleteFunc(slices.Clone(cfg.Stacks), func(s string) bool {
			return s == oldPreset || s == *c.Preset
		})
		if slices.Contains(components.Stacks(), *c.Preset) {
			stacks = append(stacks, *c.Preset)
		}
		slices.Sort(stacks)
		cfg.Stacks = stacks
	}
	return cfg
}

// scopeNote names the settings that differ from the last sync, or is "".
// It also covers a language edited by hand in aikata.yaml.
func scopeNote(old config.Manifest, wasMonorepo bool, plan scaffold.Options, dryRun bool) string {
	var changes []string
	if old.Preset != plan.Preset {
		changes = append(changes, fmt.Sprintf("preset %s -> %s", old.Preset, plan.Preset))
	}
	if old.Lang != plan.Lang {
		changes = append(changes, fmt.Sprintf("lang %s -> %s", old.Lang, plan.Lang))
	}
	if wasMonorepo != plan.WithMonorepo {
		changes = append(changes, fmt.Sprintf("monorepo %t -> %t", wasMonorepo, plan.WithMonorepo))
	}
	if len(changes) == 0 {
		return ""
	}
	if dryRun {
		return "Settings would change: " + strings.Join(changes, ", ") + "."
	}
	return "Settings changed: " + strings.Join(changes, ", ") + ". Later runs use them too."
}
