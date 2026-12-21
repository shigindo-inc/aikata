package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// testManifest has the kinds of text that YAML could change: trailing
// spaces, tabs, a leading space, and no newline at the end.
func testManifest() Manifest {
	return BuildManifest("flutter", "ja", "2026-11-03", map[string]string{
		"SPEC.md":            "---\nupdated: 2026-11-03\n---\n\n# 仕様: 'a' \"b\"\n\n- x: y  \n\tz\n",
		"AGENTS.md":          "hello",
		"docs/adr/0001-x.md": "  indented\n\n\n",
	})
}

func TestManifest_Roundtrip(t *testing.T) {
	want := testManifest()
	body, err := MarshalManifest(want)
	if err != nil {
		t.Fatal(err)
	}
	// A checkout on Windows can turn the line endings into CRLF.
	for name, body := range map[string]string{"LF": string(body), "CRLF": strings.ReplaceAll(string(body), "\n", "\r\n")} {
		got, err := UnmarshalManifest([]byte(body))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %+v\nwant %+v", name, got, want)
		}
	}
	if again, err := MarshalManifest(want); err != nil || string(again) != string(body) {
		t.Errorf("the output differs between two runs (error: %v)", err)
	}
}

// An aikata that knows only version 1 must stop on version 2: it would
// write the file back without the text.
func TestManifest_OldReaderFails(t *testing.T) {
	body, err := MarshalManifest(testManifest())
	if err != nil {
		t.Fatal(err)
	}
	var old struct {
		Files []struct {
			Path string `yaml:"path"`
		} `yaml:"files"`
	}
	if err := yaml.Unmarshal(body, &old); err == nil {
		t.Error("the version 1 shape can read a version 2 manifest")
	}
}

const manifestV1 = `version: 1
preset: standard
lang: en
files:
    - path: SPEC.md
      sha256: aa
    - path: AGENTS.md
      sha256: bb
`

func TestLoadManifest_V1(t *testing.T) {
	root := t.TempDir()
	write := func(body string) {
		if err := os.MkdirAll(filepath.Join(root, PrimaryDir), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(ManifestPath(root), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(manifestV1)
	if _, err := LoadManifest(root); !errors.Is(err, ErrOldManifest) {
		t.Errorf("LoadManifest = %v, want ErrOldManifest", err)
	}
	want := ManifestV1{Preset: "standard", Lang: "en", Hashes: map[string]string{"SPEC.md": "aa", "AGENTS.md": "bb"}}
	if got, err := LoadManifestV1(root); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("LoadManifestV1 = %+v, %v, want %+v", got, err, want)
	}
	if got, err := ManifestPaths(root); err != nil || !reflect.DeepEqual(got, []string{"AGENTS.md", "SPEC.md"}) {
		t.Errorf("ManifestPaths = %v, %v", got, err)
	}
	write(strings.Replace(manifestV1, "      sha256: bb\n", "", 1))
	if _, err := LoadManifestV1(root); err == nil {
		t.Error("LoadManifestV1 accepted an entry without a hash")
	}
}

func TestUnmarshalManifest_MissingVersionIsError(t *testing.T) {
	body := []byte("preset: standard\nlang: en\nfiles: {}\n")
	_, err := UnmarshalManifest(body)
	if err == nil {
		t.Fatalf("expected error for missing version")
	}
	if !strings.Contains(err.Error(), "version") {
		t.Errorf("error should mention version: %v", err)
	}
}

func TestUnmarshalManifest_GarbledYAML(t *testing.T) {
	_, err := UnmarshalManifest([]byte("not: yaml: at all: : :"))
	if err == nil {
		t.Fatalf("expected parse error for garbled YAML")
	}
}

func TestSaveAndLoadManifest(t *testing.T) {
	root := t.TempDir()
	m := BuildManifest("standard", "en", "2026-11-03", map[string]string{"AGENTS.md": "content"})
	if err := SaveManifest(root, m); err != nil {
		t.Fatalf("SaveManifest: %v", err)
	}
	// File should land under .aikata/manifest.yaml.
	expectedPath := filepath.Join(root, PrimaryDir, ManifestFilename)
	if expectedPath != ManifestPath(root) {
		t.Errorf("ManifestPath = %q, want %q", ManifestPath(root), expectedPath)
	}
	got, err := LoadManifest(root)
	if err != nil {
		t.Fatalf("LoadManifest: %v", err)
	}
	if got.Preset != "standard" || len(got.Files) != 1 || got.Files["AGENTS.md"].Text != "content" {
		t.Errorf("LoadManifest roundtrip drift: %+v", got)
	}
}

func TestLoadManifest_MissingReturnsErrNotExist(t *testing.T) {
	root := t.TempDir()
	_, err := LoadManifest(root)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("LoadManifest on empty dir = %v, want fs.ErrNotExist", err)
	}
}
