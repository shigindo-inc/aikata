package repolint

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// directWriteRE matches the calls that truncate a file before writing it. A
// crash between the two steps leaves the user's document empty or cut short.
var directWriteRE = regexp.MustCompile(`\bos\.(WriteFile|Create|OpenFile)\(`)

// directWriteAllowed lists the files that may write directly, with the
// reason. Everything else writes through internal/atomicfile.
var directWriteAllowed = map[string]string{
	"internal/atomicfile/atomicfile.go": "the one place that implements the replacement",
	"internal/release/download.go":      "writes a download into a fresh temporary directory, never a project file",
}

func TestFilesAreReplacedWhole(t *testing.T) {
	root := repoRoot(t)
	for _, top := range []string{"internal", "cmd"} {
		err := filepath.WalkDir(filepath.Join(root, top), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			if _, ok := directWriteAllowed[rel]; ok {
				return nil
			}
			body, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for i, line := range strings.Split(string(body), "\n") {
				if strings.HasPrefix(strings.TrimSpace(line), "//") {
					continue
				}
				if directWriteRE.MatchString(line) {
					t.Errorf("%s:%d writes a file directly; use atomicfile.Write so a crash cannot leave it half written", rel, i+1)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
