package sync

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shigindo-inc/aikata/internal/config"
)

const gitGuideRel = "docs/workflows/git.md"

func setGitMode(t *testing.T, root string, mode config.GitMode) {
	t.Helper()
	cfg, err := config.Load(root)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	cfg.Workflows = []string{config.GitWorkflow}
	cfg.Git.Mode = mode
	if err := config.Save(root, cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}
}

func readGuide(t *testing.T, root string) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(gitGuideRel)))
	if err != nil {
		t.Fatalf("read guide: %v", err)
	}
	return string(body)
}

func TestRun_GitMode_SwitchRewritesGuide(t *testing.T) {
	for _, to := range []config.GitMode{config.GitModeDirect, config.GitModeWorktree} {
		t.Run(string(to), func(t *testing.T) {
			root := t.TempDir()
			seedStandardProject(t, root)
			enableWorkflowGit(t, root)
			setGitMode(t, root, to)

			res := runSync(t, root, Options{})
			if got := statusOf(res, gitGuideRel); got != StatusUpstreamApplied {
				t.Errorf("status = %q, want %q", got, StatusUpstreamApplied)
			}
			if !strings.Contains(readGuide(t, root), "`git.mode: "+string(to)+"`") {
				t.Errorf("guide should state mode %q after sync", to)
			}
			if got := statusOf(runSync(t, root, Options{}), gitGuideRel); got != StatusUnchanged {
				t.Errorf("second sync: status = %q, want %q", got, StatusUnchanged)
			}
		})
	}
}

// Running enable between editing git.mode and syncing must not hide the
// switch from sync.
func TestRun_GitMode_SwitchSurvivesReenable(t *testing.T) {
	root := t.TempDir()
	seedStandardProject(t, root)
	enableWorkflowGit(t, root)
	setGitMode(t, root, config.GitModeWorktree)
	enableWorkflowGit(t, root)

	if got := statusOf(runSync(t, root, Options{}), gitGuideRel); got != StatusUpstreamApplied {
		t.Errorf("status = %q, want %q", got, StatusUpstreamApplied)
	}
	if !strings.Contains(readGuide(t, root), "`git.mode: worktree`") {
		t.Error("guide should follow the declared mode")
	}
}

func TestRun_GitMode_SwitchKeepsEditOfGuide(t *testing.T) {
	root := t.TempDir()
	seedStandardProject(t, root)
	enableWorkflowGit(t, root)
	edited := readGuide(t, root) + "\n- Our own rule.\n"
	if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(gitGuideRel)), []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	setGitMode(t, root, config.GitModeDirect)

	res := runSync(t, root, Options{})
	if got := statusOf(res, gitGuideRel); got != StatusMerged {
		t.Errorf("status = %q, want %q", got, StatusMerged)
	}
	if guide := readGuide(t, root); !strings.Contains(guide, "Our own rule.") || !strings.Contains(guide, "`git.mode: direct`") {
		t.Errorf("the guide must have the user's edit and the new mode:\n%s", guide)
	}
}

func TestRun_GitMode_UndeclaredProjectHasNoDiff(t *testing.T) {
	root := t.TempDir()
	seedStandardProject(t, root)
	setGitMode(t, root, "")
	runSync(t, root, Options{}) // writes the guide in its pre-git.mode form
	guide := readGuide(t, root)
	if strings.Contains(guide, "git.mode") {
		t.Fatalf("undeclared guide must not mention a mode; got:\n%s", guide)
	}
	cfgPath := config.PrimaryPath(root)
	before, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}

	res := runSync(t, root, Options{})
	if res.Applied != 0 || res.Conflicts != 0 {
		t.Errorf("undeclared project should have no diff: %+v", res)
	}
	after, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) || readGuide(t, root) != guide {
		t.Error("sync changed an undeclared project")
	}
}
