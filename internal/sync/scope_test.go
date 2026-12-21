package sync

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/shigindo-inc/aikata/internal/config"
	"github.com/shigindo-inc/aikata/internal/scaffold"
)

func ptr[T any](v T) *T { return &v }

func seedProject(t *testing.T, preset string, stacks ...string) string {
	t.Helper()
	root := t.TempDir()
	if err := scaffold.Run(scaffold.Options{
		ProjectName: "samplekata", Preset: preset, Stacks: stacks,
		TargetDir: root, Lang: "en", Stdout: ioDiscard{},
	}); err != nil {
		t.Fatal(err)
	}
	return root
}

func syncWith(t *testing.T, opts Options) RunResult {
	t.Helper()
	opts.Stdout, opts.Stderr = &bytes.Buffer{}, &bytes.Buffer{}
	res, err := Run(opts)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func settings(t *testing.T, root string) (config.Manifest, config.AikataYaml) {
	t.Helper()
	m, err := config.LoadManifest(root)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	return m, cfg
}

// TestRun_ScopeChange_IsSaved covers ADR 0058: both files agree after the
// run, and a plain sync afterwards has nothing to do.
func TestRun_ScopeChange_IsSaved(t *testing.T) {
	for name, tc := range map[string]struct {
		preset     string
		stacks     []string
		change     ScopeChange
		wantPreset string
		wantLang   string
		wantStacks []string
		wantMono   bool
		note       string
	}{
		"lang":            {"standard", nil, ScopeChange{Lang: ptr("ja")}, "standard", "ja", nil, false, "lang en -> ja"},
		"drop the stack":  {"typescript", []string{"typescript"}, ScopeChange{Preset: ptr("standard")}, "standard", "en", nil, false, "preset typescript -> standard"},
		"swap the stack":  {"typescript", []string{"typescript"}, ScopeChange{Preset: ptr("flutter")}, "flutter", "en", []string{"flutter"}, false, "preset typescript -> flutter"},
		"keep an enabled": {"typescript", []string{"flutter", "typescript"}, ScopeChange{Preset: ptr("standard")}, "standard", "en", []string{"flutter"}, false, "preset typescript -> standard"},
		"monorepo":        {"standard", nil, ScopeChange{WithMonorepo: ptr(true)}, "standard", "en", nil, true, "monorepo false -> true"},
	} {
		t.Run(name, func(t *testing.T) {
			root := seedProject(t, tc.preset, tc.stacks...)

			before, _ := settings(t, root)
			yamlBefore := readFile(t, root, ".aikata/aikata.yaml")
			dry := syncWith(t, Options{Root: root, Scope: tc.change, DryRun: true})
			after, _ := settings(t, root)
			if after.Preset != before.Preset || after.Lang != before.Lang || readFile(t, root, ".aikata/aikata.yaml") != yamlBefore {
				t.Error("a dry run saved the change")
			}
			if !slices.Contains(dry.Notes, "Settings would change: "+tc.note+".") {
				t.Errorf("dry-run notes = %q", dry.Notes)
			}

			res := syncWith(t, Options{Root: root, Scope: tc.change})
			if !slices.Contains(res.Notes, "Settings changed: "+tc.note+". Later runs use them too.") {
				t.Errorf("notes = %q, want %q", res.Notes, tc.note)
			}
			m, cfg := settings(t, root)
			if m.Preset != tc.wantPreset || m.Lang != tc.wantLang || cfg.Project.Lang != tc.wantLang ||
				!slices.Equal(cfg.Stacks, tc.wantStacks) || cfg.Components.Monorepo != tc.wantMono {
				t.Errorf("manifest %s/%s, config lang=%s stacks=%v monorepo=%t",
					m.Preset, m.Lang, cfg.Project.Lang, cfg.Stacks, cfg.Components.Monorepo)
			}

			again := syncWith(t, Options{Root: root})
			if again.Applied != 0 || again.Conflicts != 0 || len(again.Notes) != 0 {
				t.Errorf("the next plain sync applied %d files, notes %q", again.Applied, again.Notes)
			}
		})
	}
}

// Both records can turn monorepo on, including the pre-v2 key, so turning
// it off has to clear all of them.
func TestRun_ScopeChange_MonorepoOffStaysOff(t *testing.T) {
	root := seedProject(t, "standard")
	syncWith(t, Options{Root: root, Scope: ScopeChange{WithMonorepo: ptr(true)}})
	_, cfg := settings(t, root)
	cfg.Features = map[string]bool{"monorepo": true}
	if err := config.Save(root, cfg); err != nil {
		t.Fatal(err)
	}

	syncWith(t, Options{Root: root, Scope: ScopeChange{WithMonorepo: ptr(false)}})
	res := syncWith(t, Options{Root: root})
	for _, f := range res.Files {
		if f.Path == "docs/monorepo.md" {
			t.Errorf("monorepo came back: %+v", f)
		}
	}
	// Turning a component off never deletes the user's files (ADR 0019).
	readFile(t, root, "docs/monorepo.md")
}

func TestRun_LangEditedInConfig(t *testing.T) {
	root := seedProject(t, "standard")
	path := config.PrimaryPath(root)
	edited := strings.Replace(readFile(t, root, ".aikata/aikata.yaml"), "lang: en", "lang: ja", 1)
	if err := os.WriteFile(path, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	res := syncWith(t, Options{Root: root})
	if res.Applied == 0 || len(res.Notes) != 1 || !strings.Contains(res.Notes[0], "lang en -> ja") {
		t.Errorf("applied %d files, notes %q", res.Applied, res.Notes)
	}
	if m, _ := settings(t, root); m.Lang != "ja" {
		t.Errorf("manifest lang = %q", m.Lang)
	}
}

// The settings are saved even when a file conflicts, and the conflict is
// then accepted without repeating the flag.
func TestRun_ScopeChange_WithConflict(t *testing.T) {
	root := seedProject(t, "standard")
	readme := filepath.Join(root, "README.md")
	if err := os.WriteFile(readme, []byte("# Mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if res := syncWith(t, Options{Root: root, Scope: ScopeChange{Lang: ptr("ja")}}); res.Conflicts != 1 {
		t.Fatalf("conflicts = %d, want 1", res.Conflicts)
	}
	if m, cfg := settings(t, root); m.Lang != "ja" || cfg.Project.Lang != "ja" {
		t.Errorf("manifest lang %q, config lang %q", m.Lang, cfg.Project.Lang)
	}
	if err := os.WriteFile(readme, []byte("# Mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	syncWith(t, Options{Root: root, AcceptConflicts: []string{"README.md"}})
	res := syncWith(t, Options{Root: root})
	if res.Conflicts != 0 || res.Applied != 0 {
		t.Errorf("after accepting: %d conflicts, %d applied", res.Conflicts, res.Applied)
	}
}

// An accepted conflict belongs to the language of the last sync, even when
// aikata.yaml names another one by now.
func TestRun_AcceptConflict_UsesLastSyncedLang(t *testing.T) {
	root := seedProject(t, "standard")
	readme := filepath.Join(root, "README.md")
	if err := os.WriteFile(readme, []byte("# Mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m, cfg := settings(t, root)
	var template string
	for i, f := range m.Files {
		if f.Path == "README.md" {
			template = f.SHA256
			m.Files[i].SHA256 = strings.Repeat("0", 64)
		}
	}
	if err := config.SaveManifest(root, m); err != nil {
		t.Fatal(err)
	}
	cfg.Project.Lang = "ja"
	if err := config.Save(root, cfg); err != nil {
		t.Fatal(err)
	}
	syncWith(t, Options{Root: root, AcceptConflicts: []string{"README.md"}})
	recorded, err := config.RecordedHashes(root)
	if err != nil {
		t.Fatal(err)
	}
	if recorded["README.md"] != template {
		t.Error("the acceptance recorded another language's template")
	}
}

func TestRun_ScopeChange_Rejected(t *testing.T) {
	for name, opts := range map[string]Options{
		"minimal":         {Scope: ScopeChange{Preset: ptr("minimal")}},
		"unknown lang":    {Scope: ScopeChange{Lang: ptr("fr")}},
		"accept conflict": {Scope: ScopeChange{Lang: ptr("ja")}, AcceptConflicts: []string{"README.md"}},
	} {
		t.Run(name, func(t *testing.T) {
			root := seedProject(t, "standard")
			manifest, cfg := readFile(t, root, ".aikata/manifest.yaml"), readFile(t, root, ".aikata/aikata.yaml")
			opts.Root = root
			opts.Stdout, opts.Stderr = &bytes.Buffer{}, &bytes.Buffer{}
			if _, err := Run(opts); err == nil {
				t.Error("want an error")
			}
			if readFile(t, root, ".aikata/manifest.yaml") != manifest || readFile(t, root, ".aikata/aikata.yaml") != cfg {
				t.Error("a rejected run wrote settings")
			}
		})
	}
}
