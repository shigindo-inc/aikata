package components

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/shigindo-inc/aikata/internal/config"
)

// seedAikataConfig writes a minimal `.aikata/aikata.yaml` so the
// RecordInManifest helpers can establish project identity. Mirrors
// what `aikata init` writes for the standard preset.
func seedAikataConfig(t *testing.T, root, name, lang string) {
	t.Helper()
	cfg := config.Default(name, lang)
	if err := config.Save(root, cfg); err != nil {
		t.Fatalf("seed aikata.yaml: %v", err)
	}
}

func TestRecordInManifest_SingleFile_AddsEntry(t *testing.T) {
	tmp := t.TempDir()
	seedAikataConfig(t, tmp, "demo", "en")

	if err := UI.Add(AddContext{
		TargetDir:   tmp,
		ProjectName: "demo",
		Lang:        "en",
		Clock:       fixedClock,
		Stdout:      &bytes.Buffer{},
	}); err != nil {
		t.Fatalf("Add UI: %v", err)
	}
	m, err := config.LoadManifest(tmp)
	if err != nil {
		t.Fatalf("LoadManifest after Add: %v", err)
	}
	if !manifestHasPath(m, "UI.md") {
		t.Errorf("manifest should record UI.md after `add ui`; got files=%v", manifestPaths(m))
	}
}

func TestRecordInManifest_Memory_AddsAllRenderedPaths(t *testing.T) {
	tmp := t.TempDir()
	seedAikataConfig(t, tmp, "demo", "en")

	if err := Memory.Add(AddContext{
		TargetDir:   tmp,
		ProjectName: "demo",
		Lang:        "en",
		Clock:       fixedClock,
		Stdout:      &bytes.Buffer{},
	}); err != nil {
		t.Fatalf("Add memory: %v", err)
	}
	m, err := config.LoadManifest(tmp)
	if err != nil {
		t.Fatalf("LoadManifest after Add: %v", err)
	}
	for _, want := range []string{"docs/memory/user.md", "docs/memory/project.md"} {
		if !manifestHasPath(m, want) {
			t.Errorf("manifest should record %s after `add memory`; got files=%v", want, manifestPaths(m))
		}
	}
}

func TestRecordInManifest_PreservesPreviousEntries(t *testing.T) {
	tmp := t.TempDir()
	seedAikataConfig(t, tmp, "demo", "en")

	// Hand-author an existing manifest (simulates a prior `aikata init`
	// that recorded AGENTS.md). Subsequent `aikata add ui` must keep
	// AGENTS.md and add UI.md, not clobber the existing slate.
	initial := config.Manifest{
		Version: config.ManifestVersion,
		Preset:  "standard",
		Lang:    "en",
		Files: []config.ManifestFile{
			{Path: "AGENTS.md", SHA256: config.HashContent([]byte("agents body"))},
		},
	}
	if err := config.SaveManifest(tmp, initial); err != nil {
		t.Fatalf("seed manifest: %v", err)
	}

	if err := UI.Add(AddContext{
		TargetDir:   tmp,
		ProjectName: "demo",
		Lang:        "en",
		Clock:       fixedClock,
		Stdout:      &bytes.Buffer{},
	}); err != nil {
		t.Fatalf("Add UI: %v", err)
	}
	m, err := config.LoadManifest(tmp)
	if err != nil {
		t.Fatalf("LoadManifest: %v", err)
	}
	if !manifestHasPath(m, "AGENTS.md") {
		t.Errorf("AGENTS.md should survive the Add operation; got %v", manifestPaths(m))
	}
	if !manifestHasPath(m, "UI.md") {
		t.Errorf("UI.md missing from manifest after Add; got %v", manifestPaths(m))
	}
}

func TestRecordInManifest_Idempotent(t *testing.T) {
	tmp := t.TempDir()
	seedAikataConfig(t, tmp, "demo", "en")

	ctx := AddContext{
		TargetDir:   tmp,
		ProjectName: "demo",
		Lang:        "en",
		Clock:       fixedClock,
		Stdout:      &bytes.Buffer{},
		Stderr:      &bytes.Buffer{},
	}
	if err := UI.Add(ctx); err != nil {
		t.Fatalf("first Add: %v", err)
	}
	body1, err := os.ReadFile(filepath.Join(tmp, ".aikata", "manifest.yaml"))
	if err != nil {
		t.Fatalf("read manifest after first Add: %v", err)
	}

	if err := UI.Add(ctx); err != nil {
		t.Fatalf("second Add: %v", err)
	}
	body2, err := os.ReadFile(filepath.Join(tmp, ".aikata", "manifest.yaml"))
	if err != nil {
		t.Fatalf("read manifest after second Add: %v", err)
	}
	if !bytes.Equal(body1, body2) {
		t.Errorf("repeated Add should produce byte-identical manifests:\n--- first ---\n%s\n--- second ---\n%s", body1, body2)
	}
}

func TestRecordInManifest_NoConfig_NoOpSilent(t *testing.T) {
	// Verifies that running `aikata add ui` against a directory that
	// was never init'd (no .aikata/aikata.yaml) does NOT mint a
	// manifest. The file write still happens (legacy behaviour), but
	// no .aikata/manifest.yaml is created.
	tmp := t.TempDir()

	if err := UI.Add(AddContext{
		TargetDir:   tmp,
		ProjectName: "demo",
		Lang:        "en",
		Clock:       fixedClock,
		Stdout:      &bytes.Buffer{},
	}); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if _, err := config.LoadManifest(tmp); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("manifest should not be minted when aikata.yaml is absent; LoadManifest err=%v", err)
	}
	// And the file is still written, so the legacy behaviour is preserved.
	if _, err := os.Stat(filepath.Join(tmp, "UI.md")); err != nil {
		t.Errorf("UI.md should still be written even without aikata.yaml: %v", err)
	}
}

func TestRecordInManifest_Stack_RegistersGuide(t *testing.T) {
	tmp := t.TempDir()
	seedAikataConfig(t, tmp, "demo", "en")

	if err := Stack.Add(AddContext{
		TargetDir:   tmp,
		ProjectName: "demo",
		Lang:        "en",
		Clock:       fixedClock,
		Args:        []string{"flutter"},
		Stdout:      &bytes.Buffer{},
	}); err != nil {
		t.Fatalf("Add stack flutter: %v", err)
	}
	m, err := config.LoadManifest(tmp)
	if err != nil {
		t.Fatalf("LoadManifest: %v", err)
	}
	if !manifestHasPath(m, "docs/stacks/flutter.md") {
		t.Errorf("docs/stacks/flutter.md missing from manifest after `add stack flutter`; got %v", manifestPaths(m))
	}
}

// TestRecordInManifest_Stack_RegistersGuideEvenWhenPresent asserts the
// consistency fix that arrived alongside v0.6.3: when the stack guide
// already exists on disk (typical for v0.4.x projects with hand-rolled
// docs/stacks/<name>.md), `aikata add stack` must still record the
// template hash in the manifest so the next sync classifies any
// customisation as user-only-edit (matches singleFile / memory).
func TestRecordInManifest_Stack_RegistersGuideEvenWhenPresent(t *testing.T) {
	tmp := t.TempDir()
	seedAikataConfig(t, tmp, "demo", "en")

	// Plant a customised on-disk stack guide before running Add.
	stackDir := filepath.Join(tmp, "docs", "stacks")
	if err := os.MkdirAll(stackDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	customBody := []byte("# my custom flutter notes\n")
	stackPath := filepath.Join(stackDir, "flutter.md")
	if err := os.WriteFile(stackPath, customBody, 0o644); err != nil {
		t.Fatalf("seed custom flutter.md: %v", err)
	}

	if err := Stack.Add(AddContext{
		TargetDir:   tmp,
		ProjectName: "demo",
		Lang:        "en",
		Clock:       fixedClock,
		Args:        []string{"flutter"},
		Stdout:      &bytes.Buffer{},
		Stderr:      &bytes.Buffer{},
	}); err != nil {
		t.Fatalf("Add stack flutter (with pre-existing file): %v", err)
	}

	// File must NOT be overwritten with the template — user content wins.
	got, err := os.ReadFile(stackPath)
	if err != nil {
		t.Fatalf("read flutter.md after Add: %v", err)
	}
	if !bytes.Equal(got, customBody) {
		t.Errorf("Add overwrote user-customised flutter.md:\nbefore=%q\nafter =%q", customBody, got)
	}

	// Manifest must contain the entry — and its hash must equal the
	// **template's** hash (not the customised body's), because that's
	// the ancestor sync compares against.
	m, err := config.LoadManifest(tmp)
	if err != nil {
		t.Fatalf("LoadManifest: %v", err)
	}
	if !manifestHasPath(m, "docs/stacks/flutter.md") {
		t.Errorf("docs/stacks/flutter.md missing from manifest after `add stack` with pre-existing file; got %v", manifestPaths(m))
	}
	customHash := config.HashContent(customBody)
	for _, f := range m.Files {
		if f.Path == "docs/stacks/flutter.md" && f.SHA256 == customHash {
			t.Errorf("manifest recorded the customised body's hash; expected the template's hash so next sync sees user-only-edit. got=%s", f.SHA256)
		}
	}
}

func manifestHasPath(m config.Manifest, path string) bool {
	for _, f := range m.Files {
		if f.Path == path {
			return true
		}
	}
	return false
}

func manifestPaths(m config.Manifest) []string {
	out := make([]string, len(m.Files))
	for i, f := range m.Files {
		out[i] = f.Path
	}
	return out
}

// TestRecordInManifest_ExistingEntry pins when an entry moves: only once
// the file on disk is the new rendering.
func TestRecordInManifest_ExistingEntry(t *testing.T) {
	const path, before, after = "docs/prompts.md", "old template\n", "new template\n"
	cases := []struct {
		name   string
		onDisk string
		want   string
	}{
		{name: "file still has the old template", onDisk: before, want: before},
		{name: "file has user edits", onDisk: "edited\n", want: before},
		{name: "file is the new rendering", onDisk: after, want: after},
		{name: "file is absent", want: before},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			seedAikataConfig(t, root, "demo", "en")
			if err := RecordInManifest(root, map[string]string{path: before}); err != nil {
				t.Fatal(err)
			}
			if tc.onDisk != "" {
				full := filepath.Join(root, filepath.FromSlash(path))
				if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(full, []byte(tc.onDisk), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if err := RecordInManifest(root, map[string]string{path: after}); err != nil {
				t.Fatal(err)
			}
			m, err := config.LoadManifest(root)
			if err != nil {
				t.Fatal(err)
			}
			if len(m.Files) != 1 || m.Files[0].SHA256 != config.HashContent([]byte(tc.want)) {
				t.Errorf("manifest = %+v, want the hash of %q", m.Files, tc.want)
			}
		})
	}
}
