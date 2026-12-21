package sync

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/shigindo-inc/aikata/internal/scaffold"
)

var (
	scaffoldDay = time.Date(2026, time.November, 3, 9, 0, 0, 0, time.UTC)
	laterDay    = scaffoldDay.AddDate(0, 1, 5)
)

func on(day time.Time) func() time.Time { return func() time.Time { return day } }

func seedOn(t *testing.T, root string, day time.Time) {
	t.Helper()
	if err := scaffold.Run(scaffold.Options{
		ProjectName: "samplekata",
		Preset:      "standard",
		TargetDir:   root,
		Lang:        "en",
		Clock:       on(day),
		Stdout:      ioDiscard{},
	}); err != nil {
		t.Fatal(err)
	}
}

func syncOn(t *testing.T, root string, day time.Time) RunResult {
	t.Helper()
	res, err := Run(Options{Root: root, Clock: on(day), Stdout: &bytes.Buffer{}, Stderr: &bytes.Buffer{}})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func readFile(t *testing.T, root, path string) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(root, path))
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func writeFile(t *testing.T, root, path, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, path), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// recordOldTemplate makes the project look as if aikata had written body
// to path from an older template, and leaves body on disk.
func recordOldTemplate(t *testing.T, root, path, body string) {
	t.Helper()
	setRecorded(t, root, path, body)
	writeFile(t, root, path, body)
}

func TestRun_LaterDay_TemplatesUnchanged(t *testing.T) {
	root := t.TempDir()
	seedOn(t, root, scaffoldDay)
	edited := strings.Replace(readFile(t, root, "SPEC.md"), "updated: 2026-11-03", "updated: 2026-11-20", 1) + "\nlocal edit\n"
	writeFile(t, root, "SPEC.md", edited)
	unedited := readFile(t, root, "ARCHITECTURE.md")
	manifest := readFile(t, root, ".aikata/manifest.yaml")

	for _, day := range []time.Time{laterDay, laterDay.AddDate(0, 2, 0)} {
		res := syncOn(t, root, day)
		if res.Conflicts != 0 || res.Applied != 0 {
			t.Errorf("sync on %s: %d conflicts, %d applied, want none: %v", day.Format(time.DateOnly), res.Conflicts, res.Applied, filePaths(res))
		}
		if got := statusOf(res, "SPEC.md"); got != StatusUserOnlyEdit {
			t.Errorf("edited file: status = %q, want %q", got, StatusUserOnlyEdit)
		}
	}
	if readFile(t, root, "SPEC.md") != edited || readFile(t, root, "ARCHITECTURE.md") != unedited {
		t.Error("sync rewrote a file whose template did not change")
	}
	if readFile(t, root, ".aikata/manifest.yaml") != manifest {
		t.Error("sync changed the manifest although no template changed")
	}
}

func TestRun_LaterDay_TemplateChanged(t *testing.T) {
	root := t.TempDir()
	seedOn(t, root, scaffoldDay)
	recordOldTemplate(t, root, "ARCHITECTURE.md", "updated: 2026-11-03\nold template\n")
	recordOldTemplate(t, root, "SPEC.md", "updated: 2026-11-03\nold template\n")
	writeFile(t, root, "SPEC.md", "updated: 2026-11-03\nold template\nlocal edit\n")

	res := syncOn(t, root, laterDay)
	if got := statusOf(res, "ARCHITECTURE.md"); got != StatusUpstreamApplied {
		t.Errorf("unedited file: status = %q, want %q", got, StatusUpstreamApplied)
	}
	if !strings.Contains(readFile(t, root, "ARCHITECTURE.md"), "updated: 2026-12-08") {
		t.Error("a changed template must be rendered with the current date")
	}
	if got := statusOf(res, "SPEC.md"); got != StatusConflict {
		t.Errorf("edited file: status = %q, want %q", got, StatusConflict)
	}
}

// TestRun_ConflictedRun_RecordsOtherFiles: a file sync just updated must
// not conflict on the next run because another file still does.
func TestRun_ConflictedRun_RecordsOtherFiles(t *testing.T) {
	root := t.TempDir()
	seedOn(t, root, scaffoldDay)
	recordOldTemplate(t, root, "ARCHITECTURE.md", "old template\n")
	recordOldTemplate(t, root, "SPEC.md", "old template\n")
	writeFile(t, root, "SPEC.md", "old template\nlocal edit\n")
	oldSpec := recordedText(t, root, "SPEC.md")

	if res := syncOn(t, root, laterDay); res.Conflicts != 1 {
		t.Fatalf("conflicts = %d, want 1: %v", res.Conflicts, filePaths(res))
	}
	if recordedText(t, root, "SPEC.md") != oldSpec {
		t.Error("the conflicted file's entry moved before its resolution was accepted")
	}

	nextDay := laterDay.AddDate(0, 0, 1)
	res := syncOn(t, root, nextDay)
	if got := statusOf(res, "ARCHITECTURE.md"); got != StatusUnchanged {
		t.Errorf("updated file on the next day: status = %q, want %q", got, StatusUnchanged)
	}

	writeFile(t, root, "SPEC.md", "resolved\n")
	if _, err := Run(Options{Root: root, Clock: on(nextDay), AcceptConflicts: []string{"SPEC.md"}, Stdout: &bytes.Buffer{}, Stderr: &bytes.Buffer{}}); err != nil {
		t.Fatal(err)
	}
	res = syncOn(t, root, nextDay.AddDate(0, 0, 1))
	if got := statusOf(res, "SPEC.md"); res.Conflicts != 0 || got != StatusUserOnlyEdit {
		t.Errorf("accepted file on a later day: status = %q, conflicts = %d", got, res.Conflicts)
	}
}

// TestAcceptConflict_TemplateSideTaken: the resolved file equals the
// template, which the markers show as of the recorded date.
func TestAcceptConflict_TemplateSideTaken(t *testing.T) {
	for name, acceptDay := range map[string]time.Time{
		"same day": laterDay,
		"next day": laterDay.AddDate(0, 0, 1),
	} {
		t.Run(name, func(t *testing.T) {
			other := t.TempDir()
			seedOn(t, other, scaffoldDay)
			resolved := readFile(t, other, "SPEC.md")

			root := t.TempDir()
			seedOn(t, root, scaffoldDay)
			recordOldTemplate(t, root, "SPEC.md", "old template\n")
			writeFile(t, root, "SPEC.md", "old template\nlocal edit\n")
			if res := syncOn(t, root, laterDay); res.Conflicts != 1 {
				t.Fatalf("conflicts = %d, want 1: %v", res.Conflicts, filePaths(res))
			}

			writeFile(t, root, "SPEC.md", resolved)
			if _, err := Run(Options{Root: root, Clock: on(acceptDay), AcceptConflicts: []string{"SPEC.md"}, Stdout: &bytes.Buffer{}, Stderr: &bytes.Buffer{}}); err != nil {
				t.Fatal(err)
			}
			if recordedText(t, root, "SPEC.md") != resolved {
				t.Error("the accepted file was not recorded")
			}
		})
	}
}

// TestRun_ConflictWithoutEntry_StaysUnrecorded: a user's own file at a
// path aikata newly renders has no baseline until it is accepted.
func TestRun_ConflictWithoutEntry_StaysUnrecorded(t *testing.T) {
	root := t.TempDir()
	seedOn(t, root, scaffoldDay)
	dropRecorded(t, root, "SPEC.md")
	writeFile(t, root, "SPEC.md", "my own spec\n")

	if res := syncOn(t, root, scaffoldDay); res.Conflicts != 1 {
		t.Fatalf("conflicts = %d, want 1: %v", res.Conflicts, filePaths(res))
	}
	if recordedText(t, root, "SPEC.md") != "" {
		t.Error("the conflicted file was recorded without being accepted")
	}
}
