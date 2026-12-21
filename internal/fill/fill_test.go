package fill

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shigindo-inc/aikata/internal/config"
	"github.com/shigindo-inc/aikata/internal/managed"
	"github.com/shigindo-inc/aikata/internal/scaffold"
)

// run is a test helper that invokes fill.Run against root with output
// discarded, failing the test on error.
func run(t *testing.T, root string) Result {
	t.Helper()
	res, err := Run(Options{Root: root, Stdout: io.Discard, Stderr: io.Discard})
	if err != nil {
		t.Fatalf("fill.Run: %v", err)
	}
	return res
}

func contains(ss []string, want string) bool {
	for _, s := range ss {
		if s == want {
			return true
		}
	}
	return false
}

// TestFill_AdoptsUnmanagedRepo covers the originating use case: a repo
// with a hand-written AGENTS.md and nothing else gets the missing
// standard documents written, the hand-written file is preserved, and the
// repo becomes aikata-managed.
func TestFill_AdoptsUnmanagedRepo(t *testing.T) {
	tmp := t.TempDir()
	handwritten := "---\ntitle: handwritten\n---\n# Custom AGENTS\nmy rules\n"
	if err := os.WriteFile(filepath.Join(tmp, "AGENTS.md"), []byte(handwritten), 0o644); err != nil {
		t.Fatalf("seed AGENTS.md: %v", err)
	}

	res := run(t, tmp)

	if res.Managed {
		t.Errorf("expected Managed=false for an unmanaged repo")
	}
	if res.Preset != "standard" {
		t.Errorf("expected standard scope for an unmanaged repo, got %q", res.Preset)
	}
	// The standard-only docs must be written; the hand-written AGENTS.md
	// must be skipped (preserved).
	for _, want := range []string{"SPEC.md", "ARCHITECTURE.md", "GLOSSARY.md", "ROADMAP.md"} {
		if !contains(res.Written, want) {
			t.Errorf("expected %s in Written, got %v", want, res.Written)
		}
		if _, err := os.Stat(filepath.Join(tmp, want)); err != nil {
			t.Errorf("expected %s on disk: %v", want, err)
		}
	}
	if !contains(res.Skipped, "AGENTS.md") {
		t.Errorf("expected AGENTS.md in Skipped, got %v", res.Skipped)
	}
	if got, err := os.ReadFile(filepath.Join(tmp, "AGENTS.md")); err != nil || string(got) != handwritten {
		t.Errorf("AGENTS.md must be left untouched; err=%v content=%q", err, string(got))
	}
	// The repo is now aikata-managed.
	for _, p := range []string{".aikata/aikata.yaml", ".aikata/manifest.yaml"} {
		if _, err := os.Stat(filepath.Join(tmp, filepath.FromSlash(p))); err != nil {
			t.Errorf("expected %s after adoption: %v", p, err)
		}
	}
}

// TestFill_ManifestRecordsUpstreamNotDisk pins the merge-safety
// invariant: the manifest ancestor for a hand-edited file is the UPSTREAM
// rendering, not the on-disk content. That is what makes the next
// `aikata sync` classify the user's edits as `user-only-edit` (preserve)
// rather than overwriting them.
func TestFill_ManifestRecordsUpstreamNotDisk(t *testing.T) {
	tmp := t.TempDir()
	handwritten := "# totally custom AGENTS that differs from the template\n"
	if err := os.WriteFile(filepath.Join(tmp, "AGENTS.md"), []byte(handwritten), 0o644); err != nil {
		t.Fatalf("seed AGENTS.md: %v", err)
	}

	run(t, tmp)

	m, err := config.LoadManifest(tmp)
	if err != nil {
		t.Fatalf("load manifest: %v", err)
	}
	if got := m.Files["AGENTS.md"].Text; got == "" || got == handwritten {
		t.Errorf("manifest recorded %q for AGENTS.md, want the template: sync would overwrite the user's file", got)
	}
}

// TestFill_Idempotent verifies a second run on a complete project writes
// nothing.
func TestFill_Idempotent(t *testing.T) {
	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, "AGENTS.md"), []byte("# x\n"), 0o644); err != nil {
		t.Fatalf("seed: %v", err)
	}
	run(t, tmp)
	res := run(t, tmp)
	if len(res.Written) != 0 {
		t.Errorf("second fill should write nothing, wrote %v", res.Written)
	}
	if len(res.Skipped) == 0 {
		t.Errorf("second fill should report the existing files as skipped")
	}
}

// TestFill_RestoresDeletedDocInManagedProject covers the managed path: a
// standard project that lost a canonical doc gets exactly that doc back,
// leaving every other file untouched, and is reported as Managed.
func TestFill_RestoresDeletedDocInManagedProject(t *testing.T) {
	tmp := t.TempDir()
	if err := scaffold.Run(scaffold.Options{
		ProjectName: "managedproj",
		Preset:      "standard",
		TargetDir:   tmp,
		Lang:        "en",
	}); err != nil {
		t.Fatalf("scaffold standard: %v", err)
	}

	before, err := os.ReadFile(filepath.Join(tmp, "SPEC.md"))
	if err != nil {
		t.Fatalf("read SPEC before: %v", err)
	}
	if err := os.Remove(filepath.Join(tmp, "ARCHITECTURE.md")); err != nil {
		t.Fatalf("delete ARCHITECTURE.md: %v", err)
	}

	res := run(t, tmp)

	if !res.Managed {
		t.Errorf("expected Managed=true for an already-scaffolded project")
	}
	if len(res.Written) != 1 || res.Written[0] != "ARCHITECTURE.md" {
		t.Errorf("expected only ARCHITECTURE.md restored, got %v", res.Written)
	}
	if _, err := os.Stat(filepath.Join(tmp, "ARCHITECTURE.md")); err != nil {
		t.Errorf("ARCHITECTURE.md should be restored: %v", err)
	}
	// An untouched file is byte-identical to before.
	if after, err := os.ReadFile(filepath.Join(tmp, "SPEC.md")); err != nil || string(after) != string(before) {
		t.Errorf("SPEC.md must be left untouched; err=%v", err)
	}
}

// TestFill_RestoresGitGuideInDeclaredMode covers the fill half of ADR
// 0053: a missing guide comes back in the mode aikata.yaml declares.
func TestFill_RestoresGitGuideInDeclaredMode(t *testing.T) {
	tmp := t.TempDir()
	cfg := config.Default("demo", "en")
	cfg.Workflows = []string{config.GitWorkflow}
	cfg.Git.Mode = config.GitModeWorktree
	if err := config.Save(tmp, cfg); err != nil {
		t.Fatal(err)
	}
	run(t, tmp)
	body, err := os.ReadFile(filepath.Join(tmp, "docs", "workflows", "git.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "`git.mode: worktree`") {
		t.Errorf("guide should follow the declared mode; got:\n%s", body)
	}
}

// TestFill_KeepsPendingModeSwitchVisibleToSync: fill leaves the existing
// guide alone, so it must leave the guide's baseline alone too.
func TestFill_KeepsPendingModeSwitchVisibleToSync(t *testing.T) {
	tmp := t.TempDir()
	cfg := config.Default("demo", "en")
	cfg.Workflows = []string{config.GitWorkflow}
	cfg.Git.Mode = config.GitModeBranch
	if err := config.Save(tmp, cfg); err != nil {
		t.Fatal(err)
	}
	run(t, tmp)
	baseline := func() string {
		t.Helper()
		m, err := config.LoadManifest(tmp)
		if err != nil {
			t.Fatal(err)
		}
		text := m.Files["docs/workflows/git.md"].Text
		if text == "" {
			t.Fatal("guide is not in the manifest")
		}
		return text
	}
	before := baseline()

	cfg.Git.Mode = config.GitModeWorktree
	if err := config.Save(tmp, cfg); err != nil {
		t.Fatal(err)
	}
	run(t, tmp)
	if baseline() != before {
		t.Error("fill moved the baseline of a guide it did not write")
	}
}

// TestFill_KeepsLinesAddedInsideBlock covers ADR 0056. The manifest must
// record the refreshed block, or the next template change would take
// aikata's own lines for the user's.
func TestFill_KeepsLinesAddedInsideBlock(t *testing.T) {
	root := t.TempDir()
	run(t, root)
	path := filepath.Join(root, ".gitignore")
	filled, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, managed.Frame([]byte("OLD-TEMPLATE\nkey-*.json\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := config.LoadManifest(root)
	if err != nil {
		t.Fatal(err)
	}
	want := m.Files[".gitignore"]
	m.Files[".gitignore"] = config.Rendering{Date: want.Date, Text: "OLD-TEMPLATE\n"}
	if err := config.SaveManifest(root, m); err != nil {
		t.Fatal(err)
	}

	res := run(t, root)
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(filled)+"\nOLD-TEMPLATE\nkey-*.json\n" {
		t.Errorf("after fill:\n%s", got)
	}
	if len(res.Notes) != 1 || !strings.Contains(res.Notes[0], "key-*.json") {
		t.Errorf("notes = %q, want the moved line", res.Notes)
	}
	if m, err = config.LoadManifest(root); err != nil {
		t.Fatal(err)
	}
	if m.Files[".gitignore"].Text != want.Text {
		t.Error("the manifest does not record the refreshed block")
	}
}

// The language comes from aikata.yaml, as in enable (ADR 0058). The manifest
// fills in only when that file is gone.
func TestFill_Lang(t *testing.T) {
	for name, tc := range map[string]struct {
		dropConfig bool
		want       string
	}{
		"config wins":       {false, "ja"},
		"manifest restores": {true, "en"},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			run(t, root)
			cfg, err := config.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			cfg.Project.Lang = "ja"
			if err := config.Save(root, cfg); err != nil {
				t.Fatal(err)
			}
			if tc.dropConfig {
				if err := os.Remove(config.PrimaryPath(root)); err != nil {
					t.Fatal(err)
				}
			}
			if res := run(t, root); res.Lang != tc.want {
				t.Errorf("lang = %q, want %q", res.Lang, tc.want)
			}
		})
	}
}

func TestFill_OldManifest_WritesNothing(t *testing.T) {
	root := t.TempDir()
	if err := config.Save(root, config.Default("demo", "en")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config.ManifestPath(root), []byte("version: 1\npreset: standard\nlang: en\nfiles: []\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(Options{Root: root, Stdout: io.Discard, Stderr: io.Discard}); !errors.Is(err, config.ErrOldManifest) {
		t.Errorf("error = %v, want ErrOldManifest", err)
	}
	if _, err := os.Stat(filepath.Join(root, "AGENTS.md")); !os.IsNotExist(err) {
		t.Error("fill wrote a document")
	}
}
