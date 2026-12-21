package config

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"slices"

	"gopkg.in/yaml.v3"
)

// This file reads version 1 of the manifest, which aikata wrote from v0.5
// to v0.18. Remove it at v1.0, together with internal/sync/migrate.go: a
// project that skips every release until then can use `--rebaseline`
// (issue #220).

// ManifestV1 is a version 1 manifest. Hashes holds the SHA-256 of each
// rendered template by path.
type ManifestV1 struct {
	Preset string
	Lang   string
	Hashes map[string]string
}

// HashContent returns the digest that a version 1 manifest holds for body.
func HashContent(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

// LoadManifestV1 reads the manifest under root, which must be version 1.
func LoadManifestV1(root string) (ManifestV1, error) {
	body, err := readManifest(root)
	if err != nil {
		return ManifestV1{}, err
	}
	var raw struct {
		Preset string `yaml:"preset"`
		Lang   string `yaml:"lang"`
		Files  []struct {
			Path   string `yaml:"path"`
			SHA256 string `yaml:"sha256"`
		} `yaml:"files"`
	}
	if err := yaml.Unmarshal(body, &raw); err != nil {
		return ManifestV1{}, fmt.Errorf("config: parse manifest.yaml: %w", err)
	}
	m := ManifestV1{Preset: raw.Preset, Lang: raw.Lang, Hashes: make(map[string]string, len(raw.Files))}
	for _, f := range raw.Files {
		if f.Path == "" || f.SHA256 == "" {
			return ManifestV1{}, errors.New("config: manifest.yaml: an entry has no path or no sha256")
		}
		m.Hashes[f.Path] = f.SHA256
	}
	return m, nil
}

// ManifestPaths returns the paths that the manifest under root records, in
// either version, so that `aikata doctor` checks the same files before and
// after the conversion.
func ManifestPaths(root string) ([]string, error) {
	m, err := LoadManifest(root)
	if errors.Is(err, ErrOldManifest) {
		old, err := LoadManifestV1(root)
		if err != nil {
			return nil, err
		}
		return slices.Sorted(maps.Keys(old.Hashes)), nil
	}
	if err != nil {
		return nil, err
	}
	return slices.Sorted(maps.Keys(m.Files)), nil
}
