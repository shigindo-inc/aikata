package sync

import (
	"bytes"
	"fmt"
	"maps"
	"path/filepath"
	"strings"

	"github.com/shigindo-inc/aikata/internal/config"
	"github.com/shigindo-inc/aikata/internal/managed"
)

func hasSyncConflictMarkers(body []byte) bool {
	for line := range bytes.Lines(body) {
		switch strings.TrimRight(string(line), "\r\n") {
		case conflictLabels.Ours, conflictLabels.Base, conflictLabels.Theirs:
			return true
		}
	}
	return false
}

// acceptConflicts records the current template as the base of each named
// file, so that the next sync takes the difference for the user's edit. It
// returns the new manifest entries and writes nothing.
//
// Nothing tells a resolution from an edit that never conflicted: keeping
// the old text is a resolution too. So a path is accepted whenever its
// template changed.
func acceptConflicts(opts Options, bases map[string]config.Rendering, r *renderer, today string, isOwned func(string) bool) (RunResult, map[string]config.Rendering, error) {
	var result RunResult
	files := maps.Clone(bases)
	accepted := make(map[string]bool)
	for _, raw := range opts.AcceptConflicts {
		path := filepath.ToSlash(filepath.Clean(raw))
		if accepted[path] {
			continue
		}
		d, err := loadDocument(opts.Root, path, bases, r, today)
		if err != nil {
			return RunResult{}, nil, err
		}
		switch {
		case d.today == nil || isOwned(path) || managed.IsAppendPath(path):
			return RunResult{}, nil, fmt.Errorf("cannot accept %q: it is not a mergeable template path", raw)
		case !d.exists:
			return RunResult{}, nil, fmt.Errorf("cannot accept %q: the file does not exist", raw)
		case hasSyncConflictMarkers(d.current):
			return RunResult{}, nil, fmt.Errorf("cannot accept %q: remove the remaining sync conflict markers first", raw)
		case !d.templateChanged():
			return RunResult{}, nil, fmt.Errorf("cannot accept %q: its template has not changed, so there is no conflict to resolve", raw)
		}
		accepted[path] = true
		files[path] = *d.upstream
		result.Files = append(result.Files, FileResult{Path: path, Status: StatusResolutionAccepted})
		result.Applied++
	}
	return result, files, nil
}
