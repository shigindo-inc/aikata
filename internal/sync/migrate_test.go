package sync

import (
	"bytes"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/shigindo-inc/aikata/internal/config"
	"github.com/shigindo-inc/aikata/internal/managed"
)

// downgradeManifest rewrites the manifest under root as version 1, which
// holds the hash of each text.
func downgradeManifest(t *testing.T, root string) {
	t.Helper()
	m := loadRecorded(t, root)
	var b strings.Builder
	fmt.Fprintf(&b, "version: 1\npreset: %s\nlang: %s\nfiles:\n", m.Preset, m.Lang)
	for _, path := range slices.Sorted(maps.Keys(m.Files)) {
		fmt.Fprintf(&b, "    - path: %s\n      sha256: %s\n", path, config.HashContent([]byte(m.Files[path].Text)))
	}
	writeFile(t, root, ".aikata/manifest.yaml", b.String())
}

func TestConvert_KeepsWhatEachFileReceived(t *testing.T) {
	root := t.TempDir()
	seedOn(t, root, scaffoldDay)
	edited := readFile(t, root, "SPEC.md") + "\nlocal edit\n"
	writeFile(t, root, "SPEC.md", edited)
	want := loadRecorded(t, root)
	downgradeManifest(t, root)
	old := readFile(t, root, ".aikata/manifest.yaml")

	res, err := Run(Options{Root: root, DryRun: true, Clock: on(laterDay), Stdout: &bytes.Buffer{}, Stderr: &bytes.Buffer{}})
	if err != nil {
		t.Fatal(err)
	}
	if readFile(t, root, ".aikata/manifest.yaml") != old || !strings.Contains(strings.Join(res.Notes, "\n"), "Would convert") {
		t.Errorf("a dry run must announce the conversion and not write it: %q", res.Notes)
	}

	res = syncOn(t, root, laterDay)
	if res.Conflicts != 0 || res.Applied != 0 || statusOf(res, "SPEC.md") != StatusUserOnlyEdit {
		t.Errorf("sync = %+v, want no change", res)
	}
	if !strings.Contains(strings.Join(res.Notes, "\n"), "Converted") {
		t.Errorf("the conversion was not announced: %q", res.Notes)
	}
	got := loadRecorded(t, root)
	if len(got.Files) != len(want.Files) {
		t.Errorf("%d entries, want %d", len(got.Files), len(want.Files))
	}
	for path, entry := range want.Files {
		if got.Files[path].Text != entry.Text {
			t.Errorf("%s: the converted entry has another text than the hash stood for", path)
		}
	}
	if got.Files["SPEC.md"].Date != "2026-11-03" {
		t.Errorf("SPEC.md: date = %q, want the day it was rendered", got.Files["SPEC.md"].Date)
	}
	if res := syncOn(t, root, laterDay); strings.Contains(strings.Join(res.Notes, "\n"), "onverted") {
		t.Error("the second run converted again")
	}
}

func TestConvert_TemplateChanged(t *testing.T) {
	root := t.TempDir()
	seedOn(t, root, scaffoldDay)
	recordOldTemplate(t, root, "ARCHITECTURE.md", "old template\n")
	recordOldTemplate(t, root, "SPEC.md", "old template\n")
	writeFile(t, root, "SPEC.md", "old template\nlocal edit\n")
	gitignore := "OLD-RULE\n"
	setRecorded(t, root, ".gitignore", gitignore)
	writeFile(t, root, ".gitignore", "mine\n\n"+string(managed.Frame([]byte(gitignore))))
	downgradeManifest(t, root)

	res := syncOn(t, root, laterDay)
	for path, want := range map[string]Status{
		"ARCHITECTURE.md": StatusUpstreamApplied,
		"SPEC.md":         StatusConflict, // its old text is gone
		".gitignore":      StatusUpstreamApplied,
	} {
		if got := statusOf(res, path); got != want {
			t.Errorf("%s: status = %q, want %q", path, got, want)
		}
	}
	if got := readFile(t, root, ".gitignore"); strings.Contains(got, "OLD-RULE") || !strings.Contains(got, "mine") {
		t.Errorf(".gitignore kept the old rule or lost the user's:\n%s", got)
	}

	writeFile(t, root, "SPEC.md", "resolved\n")
	if _, err := Run(Options{Root: root, Clock: on(laterDay), AcceptConflicts: []string{"SPEC.md"}, Stdout: &bytes.Buffer{}, Stderr: &bytes.Buffer{}}); err != nil {
		t.Fatal(err)
	}
	if got := statusOf(syncOn(t, root, laterDay), "SPEC.md"); got != StatusUserOnlyEdit {
		t.Errorf("after acceptance: status = %q, want %q", got, StatusUserOnlyEdit)
	}
}

// A resolution from before the upgrade can be accepted first; the result
// must be a manifest that the next run can read.
func TestConvert_DuringAcceptance(t *testing.T) {
	root := t.TempDir()
	seedOn(t, root, scaffoldDay)
	m := loadRecorded(t, root)
	m.Files["docs/no-longer-rendered.md"] = config.Rendering{Date: "2026-11-03", Text: "gone\n"}
	saveRecorded(t, root, m)
	setRecorded(t, root, "SPEC.md", "old template\n")
	writeFile(t, root, "SPEC.md", "resolved\n")
	downgradeManifest(t, root)

	if _, err := Run(Options{Root: root, Clock: on(laterDay), AcceptConflicts: []string{"SPEC.md"}, Stdout: &bytes.Buffer{}, Stderr: &bytes.Buffer{}}); err != nil {
		t.Fatal(err)
	}
	if res := syncOn(t, root, laterDay); res.Conflicts != 0 || res.Applied != 0 {
		t.Errorf("sync after acceptance = %+v, want no change", res)
	}
}

func TestConvert_RespectsDeletion(t *testing.T) {
	root := t.TempDir()
	seedOn(t, root, scaffoldDay)
	removeFile(t, root, "docs/troubleshooting.md")
	removeFile(t, root, ".gitignore")
	downgradeManifest(t, root)
	for range 2 {
		res := syncOn(t, root, laterDay)
		for _, path := range []string{"docs/troubleshooting.md", ".gitignore"} {
			if got := statusOf(res, path); got != StatusUserDeleted {
				t.Errorf("%s: status = %q, want %q", path, got, StatusUserDeleted)
			}
		}
	}
}

func TestConvert_Reseed(t *testing.T) {
	root := t.TempDir()
	seedOn(t, root, scaffoldDay)
	setRecorded(t, root, "SPEC.md", "old template\n")
	writeFile(t, root, "SPEC.md", "mine\n")
	downgradeManifest(t, root)
	syncWith(t, Options{Root: root, Reseed: true, Clock: on(laterDay)})
	if readFile(t, root, "SPEC.md") != "mine\n" {
		t.Error("--reseed changed a document")
	}
	if res := syncOn(t, root, laterDay); res.Conflicts != 0 {
		t.Errorf("sync after --reseed = %+v, want no conflict", res)
	}
}

// TestConvert_StaleEntryOfUneditedFile: up to v0.17.0, a run with a conflict
// updated the other files but not their entries.
func TestConvert_StaleEntryOfUneditedFile(t *testing.T) {
	const path = "ARCHITECTURE.md"
	for name, staleBody := range map[string]string{
		"only the date moved":  "",
		"the template changed": "updated: 2026-10-01\nold template\n",
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			seedOn(t, root, scaffoldDay)
			if staleBody == "" {
				other := t.TempDir()
				seedOn(t, other, scaffoldDay.AddDate(0, 0, -20))
				staleBody = readFile(t, other, path)
			}
			onDisk := readFile(t, root, path)
			recordOldTemplate(t, root, path, staleBody)
			writeFile(t, root, path, onDisk)
			downgradeManifest(t, root)

			res := syncOn(t, root, laterDay)
			if got := statusOf(res, path); got != StatusUnchanged {
				t.Errorf("status = %q, want %q", got, StatusUnchanged)
			}
			if readFile(t, root, path) != onDisk {
				t.Error("sync rewrote the file")
			}
			if recordedText(t, root, path) != onDisk {
				t.Error("the entry still differs from the unedited file")
			}
			if got := statusOf(syncOn(t, root, laterDay.AddDate(0, 0, 1)), path); got != StatusUnchanged {
				t.Errorf("next run: status = %q, want %q", got, StatusUnchanged)
			}
		})
	}
}

// TestConvert_AcrossClockChange: clocks went back in New York on
// 2026-11-01. At 19:30 local time, stepping back one local day from
// Nov 1 (Nov 2 in UTC) lands on Oct 31 in UTC.
func TestConvert_AcrossClockChange(t *testing.T) {
	newYork, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	seedOn(t, root, time.Date(2026, time.November, 1, 12, 0, 0, 0, time.UTC))
	downgradeManifest(t, root)
	res := syncOn(t, root, time.Date(2026, time.December, 8, 19, 30, 0, 0, newYork))
	if res.Applied != 0 || res.Conflicts != 0 {
		t.Errorf("sync = %+v, want no change", res)
	}
}

// TestConvert_FirstManifestDay covers the oldest entry a manifest can hold.
func TestConvert_FirstManifestDay(t *testing.T) {
	root := t.TempDir()
	seedOn(t, root, firstManifestDay)
	downgradeManifest(t, root)
	if res := syncOn(t, root, laterDay); res.Applied != 0 || res.Conflicts != 0 {
		t.Errorf("sync = %+v, want no change", res)
	}
}
