package sync

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/shigindo-inc/aikata/internal/config"
)

func manifestWith(paths ...string) config.Manifest {
	files := make(map[string]string, len(paths))
	for _, path := range paths {
		files[path] = "text"
	}
	return config.BuildManifest("standard", "en", "2026-11-03", files)
}

func loadRecorded(t *testing.T, root string) config.Manifest {
	t.Helper()
	m, err := config.LoadManifest(root)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func saveRecorded(t *testing.T, root string, m config.Manifest) {
	t.Helper()
	if err := config.SaveManifest(root, m); err != nil {
		t.Fatal(err)
	}
}

// recordedText returns the template text in the manifest for path, or "".
func recordedText(t *testing.T, root, path string) string {
	t.Helper()
	return loadRecorded(t, root).Files[path].Text
}

// setRecorded makes the manifest say that the project last received text
// from the template of path.
func setRecorded(t *testing.T, root, path, text string) {
	t.Helper()
	m := loadRecorded(t, root)
	entry := m.Files[path]
	if entry.Date == "" {
		t.Fatalf("%s is not in the manifest", path)
	}
	entry.Text = text
	m.Files[path] = entry
	saveRecorded(t, root, m)
}

func dropRecorded(t *testing.T, root, path string) {
	t.Helper()
	m := loadRecorded(t, root)
	delete(m.Files, path)
	saveRecorded(t, root, m)
}

func removeFile(t *testing.T, root, path string) {
	t.Helper()
	if err := os.Remove(filepath.Join(root, filepath.FromSlash(path))); err != nil {
		t.Fatal(err)
	}
}
