package sync

import (
	"bytes"
	"strings"
	"testing"

	"github.com/shigindo-inc/aikata/internal/config"
)

// olderTemplate returns the recorded text of path with one line changed and
// the last heading removed, as if the template had gained both since.
func olderTemplate(t *testing.T, root, path string) (older, oldLine, newLine string) {
	t.Helper()
	text := recordedText(t, root, path)
	for line := range strings.Lines(text) {
		if strings.HasPrefix(line, "# ") {
			return strings.Replace(text, line, "# Old title\n", 1), "# Old title\n", line
		}
	}
	t.Fatalf("%s has no title", path)
	return "", "", ""
}

func TestRun_EditsOnDifferentLinesAreMerged(t *testing.T) {
	root := t.TempDir()
	seedOn(t, root, scaffoldDay)
	older, _, newTitle := olderTemplate(t, root, "SPEC.md")
	recordOldTemplate(t, root, "SPEC.md", older)
	edited := strings.Replace(older, "updated: 2026-11-03", "updated: 2026-11-20", 1) + "\nlocal edit\n"
	writeFile(t, root, "SPEC.md", edited)

	res := syncOn(t, root, laterDay)
	if got := statusOf(res, "SPEC.md"); got != StatusMerged || res.Conflicts != 0 || res.Applied != 1 {
		t.Fatalf("status = %q, %d conflicts, %d applied, want one %q", got, res.Conflicts, res.Applied, StatusMerged)
	}
	want := strings.Replace(edited, "# Old title\n", newTitle, 1)
	if got := readFile(t, root, "SPEC.md"); got != want {
		t.Errorf("merged file:\n%s\nwant:\n%s", got, want)
	}
	if got := statusOf(syncOn(t, root, laterDay.AddDate(0, 0, 1)), "SPEC.md"); got != StatusUserOnlyEdit {
		t.Errorf("next run: status = %q, want %q", got, StatusUserOnlyEdit)
	}
}

func TestRun_EditsOnTheSameLineConflict(t *testing.T) {
	root := t.TempDir()
	seedOn(t, root, scaffoldDay)
	older, oldTitle, newTitle := olderTemplate(t, root, "SPEC.md")
	recordOldTemplate(t, root, "SPEC.md", older)
	edited := strings.Replace(older, oldTitle, "# My title\n", 1) + "\nlocal edit\n"
	writeFile(t, root, "SPEC.md", edited)

	if res := syncOn(t, root, laterDay); res.Conflicts != 1 {
		t.Fatalf("conflicts = %d, want 1: %v", res.Conflicts, filePaths(res))
	}
	want := strings.Replace(edited, "# My title\n",
		"<<<<<<< current (your edits)\n# My title\n"+
			"||||||| ancestor (.aikata/manifest.yaml)\n"+oldTitle+
			"=======\n"+newTitle+
			">>>>>>> upstream\n", 1)
	if got := readFile(t, root, "SPEC.md"); got != want {
		t.Errorf("conflicted file:\n%s\nwant:\n%s", got, want)
	}
	if recordedText(t, root, "SPEC.md") != older {
		t.Error("the entry moved before the resolution was accepted")
	}

	// Taking the template's side needs no acceptance.
	writeFile(t, root, "SPEC.md", strings.Replace(edited, "# My title\n", newTitle, 1))
	if got := statusOf(syncOn(t, root, laterDay), "SPEC.md"); got != StatusBothMatch {
		t.Errorf("template side taken: status = %q, want %q", got, StatusBothMatch)
	}
}

func TestAcceptConflict(t *testing.T) {
	accept := func(root, path string) error {
		_, err := Run(Options{Root: root, Clock: on(laterDay), AcceptConflicts: []string{path}, Stdout: &bytes.Buffer{}, Stderr: &bytes.Buffer{}})
		return err
	}
	setup := func(t *testing.T) (root, older string) {
		root = t.TempDir()
		seedOn(t, root, scaffoldDay)
		older, oldTitle, _ := olderTemplate(t, root, "SPEC.md")
		recordOldTemplate(t, root, "SPEC.md", older)
		writeFile(t, root, "SPEC.md", strings.Replace(older, oldTitle, "# My title\n", 1))
		if res := syncOn(t, root, laterDay); res.Conflicts != 1 {
			t.Fatalf("conflicts = %d, want 1", res.Conflicts)
		}
		return root, older
	}

	t.Run("a resolution", func(t *testing.T) {
		root, older := setup(t)
		for name, resolved := range map[string]string{
			"own text":      strings.Replace(older, "# Old title", "# My title", 1),
			"the old text":  older,
			"a third title": strings.Replace(older, "# Old title", "# Third title", 1),
		} {
			setRecorded(t, root, "SPEC.md", older)
			writeFile(t, root, "SPEC.md", resolved)
			if err := accept(root, "SPEC.md"); err != nil {
				t.Errorf("%s: %v", name, err)
				continue
			}
			res := syncOn(t, root, laterDay)
			if got := statusOf(res, "SPEC.md"); got != StatusUserOnlyEdit || readFile(t, root, "SPEC.md") != resolved {
				t.Errorf("%s: status after acceptance = %q, want %q and the file kept", name, got, StatusUserOnlyEdit)
			}
		}
	})
	t.Run("a deleted file", func(t *testing.T) {
		root, _ := setup(t)
		removeFile(t, root, "SPEC.md")
		if err := accept(root, "SPEC.md"); err == nil || !strings.Contains(err.Error(), "does not exist") {
			t.Errorf("error = %v, want one that says the file does not exist", err)
		}
	})
	t.Run("rejected", func(t *testing.T) {
		root, _ := setup(t)
		manifest := readFile(t, root, ".aikata/manifest.yaml")
		for path, want := range map[string]string{
			"SPEC.md":    "conflict markers",
			"README.md":  "template has not changed",
			"nothing.md": "not a mergeable template path",
			".gitignore": "not a mergeable template path",
		} {
			if err := accept(root, path); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("%s: error = %v, want one with %q", path, err, want)
			}
		}
		if readFile(t, root, ".aikata/manifest.yaml") != manifest {
			t.Error("a rejected acceptance changed the manifest")
		}
	})
}

func TestRun_BrokenManifestIsNotUsed(t *testing.T) {
	root := t.TempDir()
	seedOn(t, root, scaffoldDay)
	manifest := readFile(t, root, ".aikata/manifest.yaml")
	for name, body := range map[string]string{
		"future version": strings.Replace(manifest, "version: 2", "version: 3", 1),
		"no version":     strings.Replace(manifest, "version: 2\n", "", 1),
		"no date":        strings.Replace(manifest, "date:", "day:", 1),
		"no text":        strings.Replace(manifest, "text:", "body:", 1),
	} {
		writeFile(t, root, ".aikata/manifest.yaml", body)
		if _, err := config.LoadManifest(root); err == nil {
			t.Errorf("%s: LoadManifest accepted it", name)
		}
		if _, err := Run(Options{Root: root, Stdout: &bytes.Buffer{}, Stderr: &bytes.Buffer{}}); err == nil {
			t.Errorf("%s: sync accepted it", name)
		}
	}
}
