package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/shigindo-inc/aikata/internal/atomicfile"

	"gopkg.in/yaml.v3"
)

// ManifestFilename is the leaf name of the per-project sync manifest
// (`.aikata/manifest.yaml`). Hand editing is not supported; `aikata sync`
// rewrites the file on every run.
const ManifestFilename = "manifest.yaml"

// ManifestVersion is the schema version of `.aikata/manifest.yaml`.
// Version 1 held a hash per file instead of the text (ADR 0061).
const ManifestVersion = 2

// ErrOldManifest signals a version 1 manifest. Only `aikata sync` converts
// it, because the conversion has to render the templates (ADR 0061).
var ErrOldManifest = errors.New(
	".aikata/manifest.yaml is from aikata v0.18 or older and does not hold the template text.\n" +
		"  Run `aikata sync` to convert it and update the documents,\n" +
		"  or `aikata sync --reseed` to convert it and leave the documents as they are")

// Manifest records the templates that a project's documents were last
// rendered from. `aikata sync` uses them as the common ancestor of its
// 3-way merge (ADR 0011 D4). The file is committed with the project, so
// that every contributor gets the same merge.
type Manifest struct {
	Version int    `yaml:"version"`
	Preset  string `yaml:"preset"`
	Lang    string `yaml:"lang"`
	// Files is keyed by the slash-separated path from the project root.
	// Version 1 had a list here, so an old aikata stops on this file
	// instead of dropping the text from it.
	Files map[string]Rendering `yaml:"files"`
}

// Rendering is a template as rendered on one day.
type Rendering struct {
	// Date is the UTC day that the template printed (time.DateOnly).
	Date string `yaml:"date"`
	Text string `yaml:"text"`
}

// RenderDate returns the date that templates print at t.
func RenderDate(t time.Time) string { return t.UTC().Format(time.DateOnly) }

// ManifestPath returns the absolute (or root-relative) path of the
// per-project manifest file under root.
func ManifestPath(root string) string {
	return filepath.Join(root, PrimaryDir, ManifestFilename)
}

// BuildManifest returns the manifest of files that were all rendered on
// date. Owned and non-template files must not be in rendered.
func BuildManifest(preset, lang, date string, rendered map[string]string) Manifest {
	files := make(map[string]Rendering, len(rendered))
	for path, text := range rendered {
		files[path] = Rendering{Date: date, Text: text}
	}
	return Manifest{Version: ManifestVersion, Preset: preset, Lang: lang, Files: files}
}

// MarshalManifest serializes m to YAML. The paths come out sorted.
func MarshalManifest(m Manifest) ([]byte, error) {
	out, err := yaml.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("config: marshal manifest.yaml: %w", err)
	}
	return out, nil
}

// UnmarshalManifest parses a manifest YAML payload. It returns
// ErrOldManifest for version 1 and rejects a version it does not know and
// an incomplete entry: a wrong ancestor would make sync overwrite edits.
func UnmarshalManifest(data []byte) (Manifest, error) {
	version, err := manifestVersion(data)
	if err != nil {
		return Manifest{}, err
	}
	if version == 1 {
		return Manifest{}, ErrOldManifest
	}
	var m Manifest
	if err := yaml.Unmarshal(data, &m); err != nil {
		return Manifest{}, fmt.Errorf("config: parse manifest.yaml: %w", err)
	}
	for path, file := range m.Files {
		if _, err := time.Parse(time.DateOnly, file.Date); err != nil {
			return Manifest{}, fmt.Errorf("config: manifest.yaml: %s: date: %w", path, err)
		}
		if file.Text == "" {
			return Manifest{}, fmt.Errorf("config: manifest.yaml: %s: text is missing", path)
		}
	}
	return m, nil
}

func manifestVersion(data []byte) (int, error) {
	var header struct {
		Version int `yaml:"version"`
	}
	if err := yaml.Unmarshal(data, &header); err != nil {
		return 0, fmt.Errorf("config: parse manifest.yaml: %w", err)
	}
	if header.Version < 1 {
		return 0, fmt.Errorf("config: manifest.yaml is missing the required %q field", "version")
	}
	if header.Version > ManifestVersion {
		return 0, fmt.Errorf("config: manifest.yaml has version %d, but this aikata reads up to version %d; upgrade aikata",
			header.Version, ManifestVersion)
	}
	return header.Version, nil
}

// LoadManifest reads .aikata/manifest.yaml under root and returns the
// parsed manifest. If the file is missing, returns (Manifest{},
// fs.ErrNotExist) so callers can distinguish "no manifest" from an
// I/O failure.
func LoadManifest(root string) (Manifest, error) {
	body, err := readManifest(root)
	if err != nil {
		return Manifest{}, err
	}
	return UnmarshalManifest(body)
}

func readManifest(root string) ([]byte, error) {
	body, err := os.ReadFile(ManifestPath(root))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fs.ErrNotExist
	}
	if err != nil {
		return nil, fmt.Errorf("config: read manifest.yaml: %w", err)
	}
	return body, nil
}

// SaveManifest writes m to .aikata/manifest.yaml under root via an
// atomic temp-file rename so the destination never sees a partial
// write. Creates the .aikata/ directory if it does not exist.
func SaveManifest(root string, m Manifest) error {
	path := ManifestPath(root)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("config: mkdir for manifest.yaml: %w", err)
	}
	body, err := MarshalManifest(m)
	if err != nil {
		return err
	}
	if err := atomicfile.Write(root, path, body, 0o644); err != nil {
		return fmt.Errorf("config: write manifest.yaml: %w", err)
	}
	return nil
}
