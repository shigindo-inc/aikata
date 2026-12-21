package scaffold

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/shigindo-inc/aikata/internal/config"
)

// TestGolden_WorkflowGit pins the git guide for each `git.mode` (ADR
// 0053). The "unset" trees hold the guide as it was before the key
// existed: a change there shows up as a sync diff in every project that
// enabled the guide without declaring a mode.
func TestGolden_WorkflowGit(t *testing.T) {
	const guide = "docs/workflows/git.md"
	for _, lang := range []string{"en", "ja"} {
		for _, mode := range append([]config.GitMode{""}, config.GitModes()...) {
			name := "workflow-git-" + string(mode)
			if mode == "" {
				name = "workflow-git-unset"
			}
			if lang != "en" {
				name += "-" + lang
			}
			t.Run(name, func(t *testing.T) {
				opts := standardOpts(t.TempDir())
				opts.Lang = lang
				opts.Workflows = []string{config.GitWorkflow}
				opts.GitMode = mode
				files, err := Render(opts)
				if err != nil {
					t.Fatalf("Render: %v", err)
				}
				tmp := t.TempDir()
				full := filepath.Join(tmp, filepath.FromSlash(guide))
				if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(full, []byte(files[guide]), 0o644); err != nil {
					t.Fatal(err)
				}
				compareWithGolden(t, goldenRoot(t, name), tmp)
			})
		}
	}
}
