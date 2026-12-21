package config

import (
	"fmt"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// GitWorkflow is the `workflows:` entry whose guide GitMode shapes.
const GitWorkflow = "git"

// GitMode is the most a project's git workflow allows. The modes nest:
// direct allows everything branch allows, and branch allows everything
// worktree allows (ADR 0053). The zero value means the project declares
// no mode.
type GitMode string

// Recognised git modes, loosest first.
const (
	GitModeDirect   GitMode = "direct"
	GitModeBranch   GitMode = "branch"
	GitModeWorktree GitMode = "worktree"
)

// DefaultGitMode is what `aikata enable workflow git` records when
// `--mode` is omitted.
const DefaultGitMode = GitModeBranch

// GitModes returns the recognised modes, loosest first.
func GitModes() []GitMode {
	return []GitMode{GitModeDirect, GitModeBranch, GitModeWorktree}
}

// ParseGitMode accepts exactly the spellings in GitModes. The match is
// case-sensitive because other tools read the value from the file as text.
func ParseGitMode(s string) (GitMode, error) {
	mode := GitMode(s)
	if !slices.Contains(GitModes(), mode) {
		return "", fmt.Errorf("unknown git mode %q (known: %s)", s, GitModeNames())
	}
	return mode, nil
}

// GitModeNames returns the recognised modes as a comma-separated list for
// messages and flag help.
func GitModeNames() string {
	names := make([]string, 0, len(GitModes()))
	for _, m := range GitModes() {
		names = append(names, string(m))
	}
	return strings.Join(names, ", ")
}

// Git holds the optional git workflow declaration (ADR 0053).
type Git struct {
	Mode GitMode `yaml:"mode"`
}

// GitBlock returns the `git:` block exactly as Marshal writes it, for
// messages and guides that ask the user to edit it by hand.
func GitBlock(mode GitMode) (string, error) {
	out, err := yaml.Marshal(struct {
		Git Git `yaml:"git"`
	}{Git{Mode: mode}})
	if err != nil {
		return "", fmt.Errorf("config: marshal git block: %w", err)
	}
	return string(out), nil
}

// validate rejects a `git:` block that would otherwise be dropped or
// misread. present reports whether the payload has a `git:` key at all,
// which the decoded struct cannot tell from an empty block.
func (g Git) validate(present bool, workflows []string) error {
	if !present {
		return nil
	}
	if g.Mode == "" {
		return fmt.Errorf("git.mode is required when `git:` is present (known: %s)", GitModeNames())
	}
	if _, err := ParseGitMode(string(g.Mode)); err != nil {
		return fmt.Errorf("git.mode: %w", err)
	}
	if !slices.Contains(workflows, GitWorkflow) {
		return fmt.Errorf("git.mode is set but `workflows:` does not list %q; add it or remove the `git:` block", GitWorkflow)
	}
	return nil
}
