package components

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shigindo-inc/aikata/internal/config"
)

const gitGuide = "docs/workflows/git.md"

func addGit(t *testing.T, root string, mode config.GitMode) (string, error) {
	t.Helper()
	var out bytes.Buffer
	err := Workflow.Add(AddContext{
		TargetDir:   root,
		ProjectName: "demo",
		Lang:        "en",
		Args:        []string{"git"},
		GitMode:     mode,
		Clock:       fixedClock,
		Stdout:      &out,
		Stderr:      &bytes.Buffer{},
	})
	return out.String(), err
}

func readFile(t *testing.T, root, rel string) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return string(body)
}

func declaredMode(t *testing.T, root string) config.GitMode {
	t.Helper()
	cfg, err := config.Load(root)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return cfg.Git.Mode
}

func TestWorkflow_GitMode_RecordedAndRendered(t *testing.T) {
	cases := map[config.GitMode]config.GitMode{
		"":                     config.GitModeBranch,
		config.GitModeDirect:   config.GitModeDirect,
		config.GitModeBranch:   config.GitModeBranch,
		config.GitModeWorktree: config.GitModeWorktree,
	}
	for requested, want := range cases {
		t.Run("mode="+string(requested), func(t *testing.T) {
			root := t.TempDir()
			seedAikataConfig(t, root, "demo", "en")
			if _, err := addGit(t, root, requested); err != nil {
				t.Fatalf("Add: %v", err)
			}
			if got := declaredMode(t, root); got != want {
				t.Errorf("git.mode = %q, want %q", got, want)
			}
			guide := readFile(t, root, gitGuide)
			if !strings.Contains(guide, "`git.mode: "+string(want)+"`") {
				t.Errorf("guide should state mode %q; got:\n%s", want, guide)
			}
			block := "git:\n    mode: " + string(want) + "\n"
			if !strings.Contains(guide, "\n```yaml\n"+block+"```\n") {
				t.Errorf("guide should show the block to edit; got:\n%s", guide)
			}
			if saved := readFile(t, root, ".aikata/aikata.yaml"); !strings.Contains(saved, "\n"+block) {
				t.Errorf("the shown block should match the saved one; got:\n%s", saved)
			}
		})
	}
}

func TestWorkflow_GitMode_ExistingGuideIsAnErrorAndChangesNothing(t *testing.T) {
	root := t.TempDir()
	seedAikataConfig(t, root, "demo", "en")
	if _, err := addGit(t, root, config.GitModeBranch); err != nil {
		t.Fatalf("first Add: %v", err)
	}
	files := []string{gitGuide, ".aikata/aikata.yaml", ".aikata/manifest.yaml"}
	before := make([]string, 0, len(files))
	for _, f := range files {
		before = append(before, readFile(t, root, f))
	}

	_, err := addGit(t, root, config.GitModeWorktree)
	if err == nil {
		t.Fatal("--mode with an existing guide should error")
	}
	for _, want := range []string{"\ngit:\n    mode: worktree\n", ".aikata/aikata.yaml", "aikata sync"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error should mention %q; got %v", want, err)
		}
	}
	for i, f := range files {
		if readFile(t, root, f) != before[i] {
			t.Errorf("%s changed on a refused --mode", f)
		}
	}
}

// A hand-written guide in a project that never enabled the workflow: the
// error has to name the registration step, because setting git.mode alone
// would leave a config that does not load.
func TestWorkflow_GitMode_UnregisteredGuide(t *testing.T) {
	root := t.TempDir()
	seedAikataConfig(t, root, "demo", "en")
	if err := os.MkdirAll(filepath.Join(root, "docs", "workflows"), 0o755); err != nil {
		t.Fatal(err)
	}
	const own = "# Our git rules\n"
	if err := os.WriteFile(filepath.Join(root, "docs", "workflows", "git.md"), []byte(own), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := addGit(t, root, config.GitModeDirect); err == nil || !strings.Contains(err.Error(), "without --mode") {
		t.Fatalf("err = %v, want one naming the registration step", err)
	}
	if _, err := addGit(t, root, ""); err != nil {
		t.Fatalf("Add without --mode: %v", err)
	}
	if got := readFile(t, root, gitGuide); got != own {
		t.Errorf("hand-written guide was changed:\n%s", got)
	}
	if got := declaredMode(t, root); got != config.DefaultGitMode {
		t.Errorf("git.mode = %q, want %q", got, config.DefaultGitMode)
	}
}

// A project that enabled the guide before git.mode existed declares
// nothing, and re-running enable must keep it that way.
func TestWorkflow_GitMode_RerunLeavesUndeclaredProjectAlone(t *testing.T) {
	root := t.TempDir()
	seedAikataConfig(t, root, "demo", "en")
	cfg, err := config.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Workflows = []string{"git"}
	if err := config.Save(root, cfg); err != nil {
		t.Fatal(err)
	}
	guide, err := RenderWorkflowGuide("git", "", SingleFileParams{Lang: "en", ProjectName: "demo", Clock: fixedClock})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "docs", "workflows"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "docs", "workflows", "git.md"), []byte(guide[gitGuide]), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := RecordInManifest(root, fixedClock(), guide); err != nil {
		t.Fatal(err)
	}
	files := []string{gitGuide, ".aikata/aikata.yaml", ".aikata/manifest.yaml"}
	before := make([]string, 0, len(files))
	for _, f := range files {
		before = append(before, readFile(t, root, f))
	}

	if _, err := addGit(t, root, ""); err != nil {
		t.Fatalf("Add: %v", err)
	}
	for i, f := range files {
		if got := readFile(t, root, f); got != before[i] {
			t.Errorf("%s changed:\n%s", f, got)
		}
	}
}

func TestWorkflow_GitMode_DeletedGuideKeepsDeclaration(t *testing.T) {
	root := t.TempDir()
	seedAikataConfig(t, root, "demo", "en")
	if _, err := addGit(t, root, config.GitModeDirect); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, "docs", "workflows", "git.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := addGit(t, root, ""); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if got := declaredMode(t, root); got != config.GitModeDirect {
		t.Errorf("git.mode = %q, want the declared direct", got)
	}
	if !strings.Contains(readFile(t, root, gitGuide), "`git.mode: direct`") {
		t.Error("restored guide should follow the declared mode")
	}
}

func TestWorkflow_GitMode_SurvivesOtherSaves(t *testing.T) {
	root := t.TempDir()
	seedAikataConfig(t, root, "demo", "en")
	if _, err := addGit(t, root, config.GitModeWorktree); err != nil {
		t.Fatal(err)
	}
	if err := EnableComponentInConfig(root, "memory"); err != nil {
		t.Fatal(err)
	}
	if got := declaredMode(t, root); got != config.GitModeWorktree {
		t.Errorf("git.mode = %q after another capability was enabled, want worktree", got)
	}
}

func TestWorkflow_GitMode_DryRun(t *testing.T) {
	root := t.TempDir()
	seedAikataConfig(t, root, "demo", "en")
	before := readFile(t, root, ".aikata/aikata.yaml")
	var out bytes.Buffer
	if err := Workflow.Add(AddContext{
		TargetDir: root, ProjectName: "demo", Lang: "en", Args: []string{"git"},
		GitMode: config.GitModeDirect, Clock: fixedClock, DryRun: true,
		Stdout: &out, Stderr: &bytes.Buffer{},
	}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "git.mode: direct") {
		t.Errorf("dry-run should announce the mode; got:\n%s", out.String())
	}
	if readFile(t, root, ".aikata/aikata.yaml") != before {
		t.Error("dry-run changed aikata.yaml")
	}
}
