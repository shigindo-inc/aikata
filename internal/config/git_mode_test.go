package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const gitModeHeader = "version: 2\nproject:\n    name: demo\n    lang: en\n"

// The exact text matters: tools without a YAML parser read the block from
// the file, so its indentation, quoting, and position are a contract.
func TestMarshal_GitModeExactShape(t *testing.T) {
	for _, mode := range GitModes() {
		t.Run(string(mode), func(t *testing.T) {
			cfg := Default("demo", "en")
			cfg.Workflows = []string{"git"}
			cfg.Git.Mode = mode
			body, err := Marshal(cfg)
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}
			want := "\nworkflows:\n    - git\ngit:\n    mode: " + string(mode) + "\ncomponents:\n"
			if !strings.Contains(string(body), want) {
				t.Errorf("marshal output should contain %q; got:\n%s", want, body)
			}
			got, err := Unmarshal(body)
			if err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}
			if got.Git.Mode != mode {
				t.Errorf("Git.Mode = %q, want %q", got.Git.Mode, mode)
			}
		})
	}
}

func TestMarshal_OmitsGitWhenUnset(t *testing.T) {
	cfg := Default("demo", "en")
	cfg.Workflows = []string{"git"}
	body, err := Marshal(cfg)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if strings.Contains(string(body), "\ngit:") {
		t.Errorf("an undeclared mode must not be written; got:\n%s", body)
	}
}

func TestUnmarshal_GitModeValidation(t *testing.T) {
	const workflows = "workflows:\n    - git\n"
	cases := []struct {
		name    string
		body    string
		want    GitMode
		wantErr string
	}{
		{name: "absent", body: workflows},
		{name: "absent without workflows", body: ""},
		{name: "direct", body: workflows + "git:\n    mode: direct\n", want: GitModeDirect},
		{name: "branch", body: workflows + "git:\n    mode: branch\n", want: GitModeBranch},
		{name: "worktree", body: workflows + "git: {mode: worktree}\n", want: GitModeWorktree},
		{name: "unknown value", body: workflows + "git:\n    mode: trunk\n", wantErr: `unknown git mode "trunk"`},
		{name: "wrong case", body: workflows + "git:\n    mode: Direct\n", wantErr: `unknown git mode "Direct"`},
		{name: "null block", body: workflows + "git:\n", wantErr: "git.mode is required"},
		{name: "empty block", body: workflows + "git: {}\n", wantErr: "git.mode is required"},
		{name: "null mode", body: workflows + "git:\n    mode:\n", wantErr: "git.mode is required"},
		{name: "misspelled key", body: workflows + "git:\n    mod: direct\n", wantErr: "git.mode is required"},
		{name: "no workflows", body: "git:\n    mode: branch\n", wantErr: "does not list"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Unmarshal([]byte(gitModeHeader + tc.body))
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err = %v, want one containing %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}
			if got.Git.Mode != tc.want {
				t.Errorf("Git.Mode = %q, want %q", got.Git.Mode, tc.want)
			}
		})
	}
}

// Load, LoadMigrated, and the v1 migration all have to reach the same check.
func TestGitMode_EveryLoadPath(t *testing.T) {
	write := func(t *testing.T, body string) string {
		t.Helper()
		root := t.TempDir()
		if err := os.MkdirAll(filepath.Join(root, PrimaryDir), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(PrimaryPath(root), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return root
	}
	loaders := map[string]func(string) (AikataYaml, error){
		"Load":             Load,
		"LoadMigrated":     func(r string) (AikataYaml, error) { c, _, err := LoadMigrated(r); return c, err },
		"PreviewMigration": func(r string) (AikataYaml, error) { c, _, err := PreviewMigration(r); return c, err },
	}
	for name, load := range loaders {
		t.Run(name, func(t *testing.T) {
			if _, err := load(write(t, gitModeHeader+"workflows: [git]\ngit: {mode: trunk}\n")); err == nil {
				t.Error("unknown mode should fail to load")
			}
			cfg, err := load(write(t, gitModeHeader+"workflows: [git]\ngit: {mode: direct}\n"))
			if err != nil {
				t.Fatalf("load: %v", err)
			}
			if cfg.Git.Mode != GitModeDirect {
				t.Errorf("Git.Mode = %q, want direct", cfg.Git.Mode)
			}
		})
	}

	root := write(t, "version: 1\nproject: {name: demo, lang: en}\nworkflows: [git]\ngit: {mode: worktree}\n")
	if _, migrated, err := LoadMigrated(root); err != nil || !migrated {
		t.Fatalf("LoadMigrated v1: migrated=%v err=%v", migrated, err)
	}
	cfg, err := Load(root)
	if err != nil {
		t.Fatalf("Load after migration: %v", err)
	}
	if cfg.Git.Mode != GitModeWorktree {
		t.Errorf("migration rewrite lost git.mode: got %q", cfg.Git.Mode)
	}
}
