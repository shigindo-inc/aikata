package sync

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/shigindo-inc/aikata/internal/config"
	"github.com/shigindo-inc/aikata/internal/managed"
	"github.com/shigindo-inc/aikata/internal/textmerge"
)

var conflictLabels = textmerge.Labels{
	Ours:   "<<<<<<< current (your edits)",
	Base:   "||||||| ancestor (.aikata/manifest.yaml)",
	Theirs: ">>>>>>> upstream",
}

// document holds the versions of one file that the merge compares.
type document struct {
	path string
	// base is what the manifest records, nil when it has no entry.
	base *config.Rendering
	// today is the current template as of today, nil when aikata no longer
	// renders the file.
	today *config.Rendering
	// upstream is the current template as of the date of base. Comparing on
	// one date leaves the date itself out of the merge (ADR 0061). Without a
	// base it equals today.
	upstream *config.Rendering
	// current is the file on disk, meaningful only when exists.
	current []byte
	exists  bool
}

// templateChanged reports whether the template differs from the one that
// the project last received.
func (d document) templateChanged() bool { return d.base == nil || d.base.Text != d.upstream.Text }

// outcome is what one sync does to one file.
type outcome struct {
	FileResult
	// write is the new content of the file, nil to leave it alone.
	write []byte
	// record is the new manifest entry, nil for none.
	record *config.Rendering
}

func loadDocument(root, path string, bases map[string]config.Rendering, r *renderer, today string) (document, error) {
	d := document{path: path}
	body, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return document{}, fmt.Errorf("sync: read %s: %w", path, err)
	}
	d.current, d.exists = body, err == nil

	if d.today, err = r.rendering(path, today); err != nil {
		return document{}, fmt.Errorf("sync: %w", err)
	}
	d.upstream = d.today
	if base, ok := bases[path]; ok {
		d.base = &base
		if d.upstream, err = r.rendering(path, base.Date); err != nil {
			return document{}, fmt.Errorf("sync: %w", err)
		}
	}
	return d, nil
}

// rendering returns one document as of date, or nil when aikata does not
// render it.
func (r *renderer) rendering(path, date string) (*config.Rendering, error) {
	documents, err := r.on(date)
	if err != nil {
		return nil, err
	}
	text, ok := documents[path]
	if !ok {
		return nil, nil
	}
	return &config.Rendering{Date: date, Text: text}, nil
}

// merge decides the outcome for one file.
func (d document) merge() (outcome, error) {
	result := func(status Status, write []byte, record *config.Rendering) (outcome, error) {
		return outcome{FileResult: FileResult{Path: d.path, Status: status}, write: write, record: record}, nil
	}
	current := string(d.current)
	switch {
	case d.today == nil && d.exists:
		return result(StatusUpstreamRemoved, nil, nil)
	case d.today == nil:
		return result(StatusUserDeleted, nil, nil)
	case d.exists && hasSyncConflictMarkers(d.current):
		return result(StatusConflict, nil, d.base)
	case !d.exists && d.base != nil:
		// The entry stays, so that a respected deletion is not undone by a
		// later run (ADR 0019).
		return result(StatusUserDeleted, nil, d.upstream)
	case managed.IsAppendPath(d.path):
		return d.mergeManaged()
	case !d.exists:
		return result(StatusUpstreamAdded, []byte(d.today.Text), d.today)
	case d.base != nil && !d.templateChanged() && current == d.base.Text:
		return result(StatusUnchanged, nil, d.base)
	case d.base != nil && !d.templateChanged():
		return result(StatusUserOnlyEdit, nil, d.base)
	case d.base != nil && current == d.base.Text:
		return result(StatusUpstreamApplied, []byte(d.today.Text), d.today)
	case current == d.today.Text:
		return result(StatusBothMatch, nil, d.today)
	}

	// Without a base every line counts as changed on both sides, so the
	// whole file becomes one conflict.
	var base string
	if d.base != nil {
		base = d.base.Text
	}
	merged, conflicts := textmerge.Merge(current, base, d.upstream.Text, conflictLabels)
	switch {
	case conflicts > 0:
		return result(StatusConflict, []byte(merged), d.base)
	case merged == current:
		return result(StatusBothMatch, nil, d.upstream)
	default:
		return result(StatusMerged, []byte(merged), d.upstream)
	}
}

// mergeManaged refreshes the marked block of a managed-append file
// (`.gitignore`) and keeps the lines around it, so such a file never gets
// conflict markers (ADR 0038). The manifest records the block's body.
func (d document) mergeManaged() (outcome, error) {
	result := outcome{FileResult: FileResult{Path: d.path, Status: StatusUpstreamApplied}, record: d.upstream}
	body := []byte(d.upstream.Text)
	if !d.exists {
		result.Status = StatusUpstreamAdded
		result.write = managed.Frame(body)
		return result, nil
	}
	var recorded string
	if d.base != nil {
		recorded = d.base.Text
	}
	// aikata v0.9.7 and older wrote the file without markers. An unedited
	// one is replaced: ApplyBlock would append a second copy of every rule.
	// An edited one is the user's content and goes through ApplyBlock.
	if d.base != nil && !managed.HasBlock(d.current) && string(d.current) == recorded {
		result.write = managed.Frame(body)
		return result, nil
	}
	merged, err := managed.ApplyBlock(d.current, body, recorded)
	if err != nil {
		return outcome{}, fmt.Errorf("sync: managed-append %s: %w", d.path, err)
	}
	if bytes.Equal(merged.Content, d.current) {
		result.Status = StatusUnchanged
		return result, nil
	}
	result.Moved = merged.Moved
	result.write = merged.Content
	return result, nil
}
