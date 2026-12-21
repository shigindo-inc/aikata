package sync

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/shigindo-inc/aikata/internal/config"
	"github.com/shigindo-inc/aikata/internal/managed"
	"github.com/shigindo-inc/aikata/internal/scaffold"
)

// firstManifestDay is the day before aikata began writing manifests
// (v0.5.0). No manifest entry was rendered on an earlier date.
var firstManifestDay = time.Date(2026, time.May, 25, 0, 0, 0, 0, time.UTC)

// renderOn renders plan with every template date set to day.
func renderOn(plan scaffold.Options, day time.Time) (map[string]string, error) {
	plan.Clock = func() time.Time { return day }
	return scaffold.Render(plan)
}

// restoreEarlierRenderings replaces a rendering in upstream with the one
// from an earlier day when only the date tells them apart, so that a later
// date alone is not taken for a template change or for an edit.
//
// Neither the manifest nor the file on disk says on which day it was
// rendered. The day is recovered by rendering earlier days until the hash
// matches, which identifies the bytes exactly. Two hashes are looked for:
//
//   - the file on disk. A match means nobody edited it, even when its entry
//     is older: up to v0.17.0, a run with a conflict updated the other files
//     and left their entries behind. This match wins.
//   - the manifest entry. A match means the template has not changed.
//
// A template that did change matches neither and keeps today's rendering.
func restoreEarlierRenderings(upstream, recorded, onDisk map[string]string, plan scaffold.Options, today time.Time) error {
	type wanted struct{ recorded, onDisk string }
	pending := make(map[string]wanted)
	for path, body := range upstream {
		w := wanted{recorded[path], onDisk[path]}
		hash := config.HashContent([]byte(body))
		if hash == w.onDisk {
			continue
		}
		if hash == w.recorded || w.recorded == w.onDisk {
			w.recorded = ""
		}
		if w != (wanted{}) {
			pending[path] = w
		}
	}
	// Today's rendering already printed any fallback notice.
	plan.Stdout = io.Discard
	// Templates print the UTC date, so the days are stepped in UTC too: in a
	// local zone, a clock change can step over one.
	for day := today.UTC().AddDate(0, 0, -1); len(pending) > 0 && !day.Before(firstManifestDay); day = day.AddDate(0, 0, -1) {
		past, err := renderOn(plan, day)
		if err != nil {
			return fmt.Errorf("render templates as of %s: %w", day.Format(time.DateOnly), err)
		}
		for path, w := range pending {
			hash := config.HashContent([]byte(past[path]))
			if hash != w.onDisk && hash != w.recorded {
				continue
			}
			upstream[path] = past[path]
			w.recorded = ""
			if hash == w.onDisk || w.onDisk == "" {
				delete(pending, path)
			} else {
				pending[path] = w
			}
		}
	}
	return nil
}

// hashOnDisk returns the hash of each file in upstream that exists under
// root and can equal a rendering. That leaves out owned paths, and
// managed-append files, which wrap the rendering in a marked block: looking
// for those would search every day on each run.
func hashOnDisk(root string, upstream map[string]string, isOwned func(string) bool) (map[string]string, error) {
	hashes := make(map[string]string, len(upstream))
	for path := range upstream {
		if isOwned(path) || managed.IsAppendPath(path) {
			continue
		}
		body, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
		hashes[path] = config.HashContent(body)
	}
	return hashes, nil
}
