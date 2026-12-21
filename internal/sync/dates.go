package sync

import (
	"fmt"
	"io"
	"time"

	"github.com/shigindo-inc/aikata/internal/config"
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

// restoreUnchangedTemplates replaces each rendering in upstream whose
// template has not changed since its manifest entry was recorded with the
// recorded rendering, so that a later date alone is not taken for a
// template change.
//
// The manifest stores a hash without a date. The date is recovered by
// rendering earlier days until the hash matches, which identifies the
// recorded bytes exactly. An entry that no day matches belongs to a
// template that did change, and keeps today's rendering.
func restoreUnchangedTemplates(upstream, ancestorHash map[string]string, plan scaffold.Options, today time.Time) error {
	pending := make(map[string]string)
	for path, body := range upstream {
		if hash, ok := ancestorHash[path]; ok && hash != config.HashContent([]byte(body)) {
			pending[path] = hash
		}
	}
	// Today's rendering already printed any fallback notice.
	plan.Stdout = io.Discard
	for day := today.AddDate(0, 0, -1); len(pending) > 0 && !day.Before(firstManifestDay); day = day.AddDate(0, 0, -1) {
		past, err := renderOn(plan, day)
		if err != nil {
			return fmt.Errorf("render templates as of %s: %w", day.Format(time.DateOnly), err)
		}
		for path, hash := range pending {
			if config.HashContent([]byte(past[path])) == hash {
				upstream[path] = past[path]
				delete(pending, path)
			}
		}
	}
	return nil
}
