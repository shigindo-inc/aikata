package sync

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/shigindo-inc/aikata/internal/config"
	"github.com/shigindo-inc/aikata/internal/managed"
)

// This file converts a version 1 manifest. Remove it at v1.0, together with
// internal/config/manifest_v1.go (issue #220).

// firstManifestDay is the day before aikata began writing manifests
// (v0.5.0). No manifest entry was rendered on an earlier date.
var firstManifestDay = time.Date(2026, time.May, 25, 0, 0, 0, 0, time.UTC)

// loadManifest returns the manifest under root. For a version 1 manifest it
// also returns the hashes, and the entries hold no rendering yet:
// recoverBases finds them once the templates can be rendered.
func loadManifest(root string) (config.Manifest, map[string]string, error) {
	m, err := config.LoadManifest(root)
	if !errors.Is(err, config.ErrOldManifest) {
		return m, nil, err
	}
	old, err := config.LoadManifestV1(root)
	if err != nil {
		return config.Manifest{}, nil, err
	}
	m = config.BuildManifest(old.Preset, old.Lang, "", nil)
	for path := range old.Hashes {
		m.Files[path] = config.Rendering{}
	}
	return m, old.Hashes, nil
}

// recoverBases finds the texts behind the hashes of a version 1 manifest.
// Three sources hold them, and a hash identifies the bytes exactly:
//
//   - the file on disk, when nobody edited it;
//   - the current template as of an earlier day, when only the date tells
//     it from the recorded one;
//   - for a file on disk that equals the current template as of an earlier
//     day, the file itself, even when its entry is older or missing: up to
//     v0.17.0, a run with a conflict updated the other files and left their
//     entries behind.
//
// A file that was edited and whose template changed matches none of them.
// It gets no entry, so the next merge has no base and conflicts once.
func recoverBases(hashes map[string]string, root string, r *renderer, now time.Time, isOwned func(string) bool) (map[string]config.Rendering, error) {
	today := config.RenderDate(now)
	documents, err := r.on(today)
	if err != nil {
		return nil, err
	}
	bases := make(map[string]config.Rendering, len(hashes))
	type wanted struct{ onDisk, recorded string }
	pending := make(map[string]wanted)
	for path, text := range documents {
		recorded, hadEntry := hashes[path]
		if isOwned(path) {
			continue
		}
		body, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		if errors.Is(err, fs.ErrNotExist) {
			if hadEntry {
				// Deleted by the user; the entry only has to exist.
				bases[path] = config.Rendering{Date: today, Text: text}
			}
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
		if managed.IsAppendPath(path) {
			if block, ok := managed.BlockBody(body); ok {
				body = block
			}
		}
		onDisk := config.HashContent(body)
		if onDisk == recorded {
			bases[path] = config.Rendering{Date: today, Text: string(body)}
		}
		if !managed.IsAppendPath(path) {
			pending[path] = wanted{onDisk: onDisk, recorded: recorded}
		}
	}

	for day := now.UTC(); len(pending) > 0 && !day.Before(firstManifestDay); day = day.AddDate(0, 0, -1) {
		date := config.RenderDate(day)
		documents, err := r.on(date)
		if err != nil {
			return nil, err
		}
		for path, w := range pending {
			switch config.HashContent([]byte(documents[path])) {
			case w.onDisk:
				bases[path] = config.Rendering{Date: date, Text: documents[path]}
				delete(pending, path)
			case w.recorded:
				bases[path] = config.Rendering{Date: date, Text: documents[path]}
			}
		}
	}
	return bases, nil
}
