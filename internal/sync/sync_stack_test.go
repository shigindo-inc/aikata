package sync

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/shigindo-inc/aikata/internal/components"
	"github.com/shigindo-inc/aikata/internal/config"
)

const flutterGuide = "docs/stacks/flutter.md"

func enableStackFlutter(t *testing.T, root string) {
	t.Helper()
	if err := components.Stack.Add(components.AddContext{
		TargetDir:   root,
		ProjectName: "samplekata",
		Lang:        "en",
		Args:        []string{"flutter"},
		Stdout:      &bytes.Buffer{},
		Stderr:      &bytes.Buffer{},
	}); err != nil {
		t.Fatalf("enable stack flutter: %v", err)
	}
}

// dropFromManifest puts a project in the state that `sync` left behind
// before it rendered enabled stacks (#210).
func dropFromManifest(t *testing.T, root, rel string) {
	t.Helper()
	m, err := config.LoadManifest(root)
	if err != nil {
		t.Fatal(err)
	}
	kept := m.Files[:0]
	for _, f := range m.Files {
		if f.Path != rel {
			kept = append(kept, f)
		}
	}
	m.Files = kept
	if err := config.SaveManifest(root, m); err != nil {
		t.Fatal(err)
	}
}

func TestRun_EnabledStack_StaysManaged(t *testing.T) {
	root := t.TempDir()
	seedStandardProject(t, root)
	enableStackFlutter(t, root)

	for i := 1; i <= 2; i++ {
		res := runSync(t, root, Options{})
		if got := statusOf(res, flutterGuide); got != StatusUnchanged {
			t.Errorf("sync %d: %s = %q, want %q", i, flutterGuide, got, StatusUnchanged)
		}
		if manifestHash(t, root, flutterGuide) == "" {
			t.Errorf("sync %d dropped %s from the manifest", i, flutterGuide)
		}
	}
}

func TestRun_EnabledStack_DroppedEntryComesBack(t *testing.T) {
	root := t.TempDir()
	seedStandardProject(t, root)
	enableStackFlutter(t, root)
	dropFromManifest(t, root, flutterGuide)

	runSync(t, root, Options{})
	if manifestHash(t, root, flutterGuide) == "" {
		t.Errorf("%s is still missing from the manifest", flutterGuide)
	}
}

func TestRun_EnabledStack_DroppedEntryKeepsEdits(t *testing.T) {
	root := t.TempDir()
	seedStandardProject(t, root)
	enableStackFlutter(t, root)
	dropFromManifest(t, root, flutterGuide)
	path := filepath.Join(root, filepath.FromSlash(flutterGuide))
	if err := os.WriteFile(path, []byte("# Our own guide\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	res := runSync(t, root, Options{})
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := statusOf(res, flutterGuide); got != StatusConflict {
		t.Errorf("%s = %q, want %q", flutterGuide, got, StatusConflict)
	}
	if !bytes.Contains(body, []byte("# Our own guide")) {
		t.Errorf("sync lost the edit:\n%s", body)
	}
}

func TestRun_StackWithoutBundledGuide_IsIgnored(t *testing.T) {
	root := t.TempDir()
	seedStandardProject(t, root)
	cfg, err := config.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Stacks = []string{"rust"}
	if err := config.Save(root, cfg); err != nil {
		t.Fatal(err)
	}

	res := runSync(t, root, Options{})
	if got := statusOf(res, "docs/stacks/rust.md"); got != "" {
		t.Errorf("docs/stacks/rust.md = %q, want it absent", got)
	}
}
