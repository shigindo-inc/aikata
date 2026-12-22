// Package sync implements `aikata sync`: pull newer aikata template
// content into an existing project without losing user edits.
//
// The merge contract is documented in ADR 0011 and ADR 0061. In short:
//
//   - `.aikata/manifest.yaml` records the text of every template as the
//     project last received it, and the date it was rendered on. That is the
//     common ancestor in a 3-way merge.
//   - sync renders the current templates as of that same date, so that the
//     date never counts as a change, and merges the two sets of edits line by
//     line.
//   - Where the user and the template changed the same lines, git-style
//     conflict markers go around those lines for the user to resolve.
//   - The manifest then records what each file received. A conflicted file
//     keeps its old entry until its resolution is accepted (ADR 0048).
//
// `aikata generate` artifacts (`CLAUDE.md`, `.cursor/rules/main.mdc`,
// …) are explicitly out of scope here — see ADR 0011 D1.
package sync

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/shigindo-inc/aikata/internal/atomicfile"
	"github.com/shigindo-inc/aikata/internal/config"
	"github.com/shigindo-inc/aikata/internal/glob"
	"github.com/shigindo-inc/aikata/internal/managed"
	"github.com/shigindo-inc/aikata/internal/templates"
)

// Status enumerates the per-file outcome of one sync run. Values
// double as the JSON envelope's `status` field so external tools can
// branch on the same set.
type Status string

const (
	// StatusUnchanged means ancestor == current == upstream; no write.
	StatusUnchanged Status = "unchanged"
	// StatusUpstreamApplied means the user had not edited the file, so
	// it was replaced with the new rendering.
	StatusUpstreamApplied Status = "upstream-applied"
	// StatusMerged means the user and upstream changed different lines,
	// and the file now has both changes.
	StatusMerged Status = "merged"
	// StatusUserOnlyEdit means the user edited the file but upstream
	// is unchanged from the manifest. The user's content is preserved
	// verbatim.
	StatusUserOnlyEdit Status = "user-only-edit"
	// StatusBothMatch means the file already has every upstream change.
	// No write is performed, but its manifest entry advances.
	StatusBothMatch Status = "both-match"
	// StatusConflict means the user and upstream changed the same lines
	// in different ways. Conflict markers were written around them; manual
	// resolution is required.
	StatusConflict Status = "conflict"
	// StatusResolutionAccepted means the upstream baseline was advanced
	// for an explicitly accepted local resolution.
	StatusResolutionAccepted Status = "resolution-accepted"
	// StatusUpstreamAdded means the file did not exist locally and
	// upstream now renders it. The file is auto-written.
	StatusUpstreamAdded Status = "upstream-added"
	// StatusUpstreamRemoved means the file was in the manifest and is
	// still on disk, but upstream no longer renders it. Left in place
	// so the user can choose; surfaced in the summary as info-level.
	StatusUpstreamRemoved Status = "upstream-removed"
	// StatusUserDeleted means the file was in the manifest, the user
	// removed it, and upstream still renders it. The deletion is
	// respected (we don't restore it) unless --restore-deletes is
	// passed (v0.5.x follow-up).
	StatusUserDeleted Status = "user-deleted"
	// StatusOwned means the path matched the project's `sync.own` glob
	// list (ADR 0025 D2). aikata treats the file as user-owned: it is
	// never rendered-compared, conflict-markered, overwritten, or
	// tracked in the manifest.
	StatusOwned Status = "owned"
)

// FileResult describes the outcome for one path in a sync run.
type FileResult struct {
	Path   string
	Status Status
	// Moved lists the lines that move out of the managed block (ADR 0056).
	Moved []string
}

// RunResult aggregates per-file outcomes plus the counts the cobra
// layer uses to format the human-readable summary.
type RunResult struct {
	Files     []FileResult
	Conflicts int
	Applied   int
	NoChange  int
	Notes     []string
}

// Options controls one sync invocation. Root must be the project
// directory; aikata reads `.aikata/aikata.yaml` and
// `.aikata/manifest.yaml` from it.
type Options struct {
	Root       string
	DryRun     bool
	Rebaseline bool
	// Reseed re-anchors an existing `.aikata/manifest.yaml` to the
	// current upstream rendering and exits without running the merge
	// (ADR 0025 D4). Only the manifest is written; no source file is
	// touched. Unlike --rebaseline (which seeds a *missing* manifest),
	// --reseed deliberately overwrites an existing one.
	Reseed bool
	// AcceptConflicts advances the upstream baseline for the named, manually
	// resolved files without writing project documents.
	AcceptConflicts []string
	// Clock is the time source for template dates; nil = time.Now.
	Clock  templates.Clock
	Stdout io.Writer
	Stderr io.Writer

	// Scope changes project settings. A run that writes saves them.
	Scope ScopeChange
}

// ErrNoManifest signals that the project has never been initialized by
// aikata, or predates the v0.5 manifest schema. The cobra layer maps
// this to an actionable message: run `aikata sync --rebaseline` to
// seed a manifest from current on-disk state. The wording emphasises
// that `--rebaseline` is non-destructive (only the manifest is written)
// to avoid the v0.6.0 footgun where users feared their source files
// would be overwritten.
var ErrNoManifest = errors.New(
	"sync: .aikata/manifest.yaml not found (project predates v0.5).\n" +
		"  Run `aikata sync --rebaseline` to record current on-disk files as the\n" +
		"  baseline. This is non-destructive — only the manifest is written;\n" +
		"  no source files are modified. After that, `aikata sync` will pull\n" +
		"  upstream template updates via 3-way merge")

// ErrNotManaged signals that `.aikata/aikata.yaml` is absent, so the
// directory is not an aikata-managed project (or was scaffolded with the
// config-lite `--scope minimal`, which intentionally cannot be synced —
// ADR 0024). The cobra layer maps this to exit code 2 with an actionable
// message instead of the raw "file does not exist", pointing the user at
// `aikata fill` (adopt / top up without overwriting) or a standard re-init.
var ErrNotManaged = errors.New(
	"sync: .aikata/aikata.yaml not found — this directory is not an aikata-managed project\n" +
		"  (or was scaffolded with --scope minimal, which is config-lite and does not support sync).\n" +
		"  Run `aikata fill` to write any missing canonical documents and adopt the repo,\n" +
		"  or re-init with `--scope standard`")

// Run performs one sync invocation against opts.Root. The return value
// is non-nil even when conflicts were detected; callers map
// RunResult.Conflicts > 0 to a non-zero exit code rather than treating
// it as an error.
func Run(opts Options) (RunResult, error) {
	if err := validateOptions(opts); err != nil {
		return RunResult{}, err
	}
	if opts.Stdout == nil {
		opts.Stdout = os.Stdout
	}
	if opts.Stderr == nil {
		opts.Stderr = os.Stderr
	}

	if opts.Clock == nil {
		opts.Clock = time.Now
	}

	// Per ADR 0011 D3, sync owns the schema migration: read via
	// LoadMigrated so any forward-migrations registered with
	// `config.aikataYamlMigrators` run before the merge sees the
	// payload. v0.5 ships with zero registered migrations, so the
	// path is effectively a pass-through; v2+ schemas slot in as
	// one-row additions to the registry.
	loadConfig := config.LoadMigrated
	if opts.DryRun || len(opts.AcceptConflicts) > 0 {
		loadConfig = config.PreviewMigration
	}
	cfg, migrated, err := loadConfig(opts.Root)
	if err != nil {
		if errors.Is(err, config.ErrFutureSchema) {
			return RunResult{}, fmt.Errorf("sync: %w; upgrade aikata via `aikata update --check`", err)
		}
		if errors.Is(err, fs.ErrNotExist) {
			// No .aikata/aikata.yaml: either an unmanaged repository, or a
			// minimal-scope project (which is config-lite and intentionally
			// cannot be synced — ADR 0024). Surface the actionable sentinel
			// (the cli maps it to exit 2 without re-wrapping) instead of the
			// raw "file does not exist".
			return RunResult{}, ErrNotManaged
		}
		return RunResult{}, fmt.Errorf("sync: load config: %w", err)
	}
	if migrated && !opts.DryRun && len(opts.AcceptConflicts) == 0 {
		if _, werr := fmt.Fprintln(opts.Stderr, "sync: migrated .aikata/aikata.yaml to the current schema version"); werr != nil {
			return RunResult{}, werr
		}
	}

	// Manifest may be absent (project predates v0.5). --rebaseline is
	// the only opt-in escape hatch; without it, refuse to proceed so
	// the user has a chance to read the docs before any merge runs.
	// The rebaseline path itself is handled below (after upstream is
	// rendered) and is intentionally non-destructive: it writes the
	// manifest from current disk state and exits without invoking the
	// 3-way merge. See ADR 0011 D4.
	manifestPresent := true
	ancestor, oldHashes, err := loadManifest(opts.Root)
	if errors.Is(err, fs.ErrNotExist) {
		manifestPresent = false
		if !opts.Rebaseline {
			return RunResult{}, ErrNoManifest
		}
	} else if err != nil {
		return RunResult{}, fmt.Errorf("sync: load manifest: %w", err)
	}

	// The conflict came from the settings of the last sync, which may
	// differ from aikata.yaml by now.
	if len(opts.AcceptConflicts) > 0 && ancestor.Lang != "" {
		cfg.Project.Lang = ancestor.Lang
	}
	wasMonorepo := derivePlan(ancestor, cfg, ScopeChange{}).WithMonorepo
	cfg = opts.Scope.apply(cfg, ancestor.Preset)
	plan := derivePlan(ancestor, cfg, opts.Scope)
	plan.TargetDir = opts.Root // not read or written by Render
	plan.Stdout = opts.Stderr  // route any fallback notice to stderr
	now := opts.Clock()
	today := config.RenderDate(now)
	renderer := newRenderer(plan)
	upstream, err := renderer.on(today)
	if err != nil {
		return RunResult{}, fmt.Errorf("sync: %w", err)
	}

	// User-owned paths (ADR 0025 D2): a path matching `sync.own` is
	// never rendered-compared, conflict-markered, overwritten, or
	// tracked in the manifest. The matcher is shared with
	// `doctor.exclude` (internal/glob).
	isOwned := func(path string) bool { return glob.MatchAny(cfg.Sync.Own, path) }

	save := func(files map[string]config.Rendering) error {
		if opts.DryRun {
			return nil
		}
		m := config.Manifest{Version: config.ManifestVersion, Preset: plan.Preset, Lang: plan.Lang, Files: files}
		if err := config.SaveManifest(opts.Root, m); err != nil {
			return fmt.Errorf("sync: save manifest: %w", err)
		}
		return nil
	}
	// seed records today's rendering of every file. Not the files on disk:
	// the next sync would take the user's edits for old template text and
	// overwrite them (ADR 0025 D1).
	seed := func() error {
		files := config.BuildManifest(plan.Preset, plan.Lang, today, upstream).Files
		maps.DeleteFunc(files, func(path string, _ config.Rendering) bool { return isOwned(path) })
		return save(files)
	}

	var notes []string
	if manifestPresent {
		if note := scopeNote(ancestor, wasMonorepo, plan, opts.DryRun); note != "" {
			notes = append(notes, note)
		}
	}
	// Saved before the documents: if a later write fails, the next run
	// continues with the same settings.
	if !opts.Scope.isZero() && !opts.DryRun {
		if err := config.SaveScope(opts.Root, cfg); err != nil {
			return RunResult{}, fmt.Errorf("sync: save settings: %w", err)
		}
	}

	// --reseed re-anchors an existing manifest to the current upstream
	// rendering and exits without running the merge (ADR 0025 D4).
	// Manifest-only write; no source file is touched. Honored whether
	// or not a manifest is already present.
	if opts.Reseed {
		result := RunResult{Notes: notes}
		if err := seed(); err != nil {
			return RunResult{}, err
		}
		result.Notes = append(result.Notes,
			"Manifest re-seeded from the current upstream rendering. Source files were not modified.")
		return result, nil
	}

	// Rebaseline path (manifest absent + --rebaseline): write the manifest
	// that `aikata init` would write now, and exit without running the
	// merge. No source file is touched.
	if !manifestPresent {
		var result RunResult
		if err := seed(); err != nil {
			return RunResult{}, err
		}
		result.Notes = append(result.Notes,
			"Manifest seeded from current upstream rendering. Source files were not modified.",
			"Local customisations will appear as `user-only-edit` on the next `aikata sync` and be preserved.")
		return result, nil
	}

	// --rebaseline against a project that already has a manifest is a
	// no-op for re-seeding (ADR 0025 D4): say so explicitly instead of
	// silently running a normal merge, and point at --reseed. The merge
	// still proceeds below.
	if opts.Rebaseline {
		if _, werr := fmt.Fprintln(opts.Stderr,
			"sync: rebaseline skipped: .aikata/manifest.yaml already present "+
				"(use --reseed to re-anchor it to the current upstream rendering)"); werr != nil {
			return RunResult{}, werr
		}
	}

	bases := ancestor.Files
	if oldHashes != nil {
		if bases, err = recoverBases(oldHashes, opts.Root, renderer, now, isOwned); err != nil {
			return RunResult{}, fmt.Errorf("sync: convert manifest: %w", err)
		}
		note := "Converted .aikata/manifest.yaml to version 2, which holds the template text. aikata v0.18 and older cannot read it."
		if opts.DryRun {
			note = strings.Replace(note, "Converted", "Would convert", 1)
		}
		notes = append(notes, note)
	}

	if len(opts.AcceptConflicts) > 0 {
		result, files, err := acceptConflicts(opts, bases, renderer, today, isOwned)
		if err != nil {
			return RunResult{}, err
		}
		result.Notes = notes
		return result, save(files)
	}

	paths := maps.Clone(upstream)
	for path := range ancestor.Files {
		paths[path] = ""
	}

	result := RunResult{Notes: notes}
	writes := make(map[string][]byte)
	files := make(map[string]config.Rendering, len(upstream))
	for _, path := range slices.Sorted(maps.Keys(paths)) {
		// Owned paths bypass the 3-way merge entirely (ADR 0025 D2).
		if isOwned(path) {
			result.Files = append(result.Files, FileResult{Path: path, Status: StatusOwned})
			result.NoChange++
			continue
		}
		d, err := loadDocument(opts.Root, path, bases, renderer, today)
		if err != nil {
			return RunResult{}, err
		}
		o, err := d.merge()
		if err != nil {
			return RunResult{}, err
		}
		result.Files = append(result.Files, o.FileResult)
		if len(o.Moved) > 0 {
			result.Notes = append(result.Notes, managed.MovedNote(path, o.Moved))
		}
		switch o.Status {
		case StatusConflict:
			result.Conflicts++
		case StatusUpstreamApplied, StatusUpstreamAdded, StatusMerged:
			result.Applied++
		default:
			result.NoChange++
		}
		if o.write != nil {
			writes[path] = o.write
		}
		if o.record != nil {
			files[path] = *o.record
		}
	}

	if opts.DryRun {
		return result, nil
	}

	for path, body := range writes {
		full := filepath.Join(opts.Root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return result, fmt.Errorf("sync: mkdir %s: %w", filepath.Dir(full), err)
		}
		if err := atomicfile.Write(opts.Root, full, body, 0o644); err != nil {
			return result, fmt.Errorf("sync: write %s: %w", full, err)
		}
	}
	if err := save(files); err != nil {
		return result, err
	}
	if result.Conflicts > 0 {
		result.Notes = append(result.Notes,
			"Conflicted files keep their old manifest entry. Remove the markers and use `aikata sync --accept-conflict <path>` to record each resolution.")
	}
	return result, nil
}
