package docmap

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/shigindo-inc/aikata/internal/atomicfile"
	"github.com/shigindo-inc/aikata/internal/config"
)

// Generate builds the document map for opts.TargetDir and writes the
// configured renderings under the aikata machine zone. The data layer
// (`docmap.yaml`) is always written; the readable view (`docmap.md`) and
// the optional `json` / `txt` / `mmd` renderers follow opts.Formats
// (default [yaml, md]). Each file is written atomically (temp file +
// rename) so a reader never sees a partial map; the `.aikata/` directory
// is created when absent.
//
// Generate is the single rebuild entry point shared by the explicit
// `aikata map` verb and the isolated lifecycle hooks; it never touches
// the manifest or sync state — freshness is guaranteed by the doctor
// check, not by merge (ADR 0044 D6).
func Generate(opts Options) error {
	m, err := Build(opts)
	if err != nil {
		return err
	}

	if err := preserveGeneration(opts.TargetDir, &m); err != nil {
		return fmt.Errorf("docmap: read previous generation: %w", err)
	}
	dir := filepath.Join(opts.TargetDir, config.PrimaryDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("docmap: mkdir %s: %w", dir, err)
	}

	for _, r := range selectedRenderers(opts.Formats) {
		body, err := r.body(m)
		if err != nil {
			return err
		}
		path := pathFor(opts.TargetDir, r.file)
		existing, err := os.ReadFile(path)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("docmap: read %s: %w", r.file, err)
		}
		if err == nil && bytes.Equal(existing, body) {
			continue
		}
		if err := atomicfile.Write(opts.TargetDir, path, body, 0o644); err != nil {
			return fmt.Errorf("docmap: write %s: %w", r.file, err)
		}
	}
	return nil
}
