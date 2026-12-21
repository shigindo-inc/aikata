package doctor

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"gopkg.in/yaml.v3"

	"github.com/shigindo-inc/aikata/internal/docmeta"
)

// ruleFile is a Markdown file under claudeRulesDir.
type ruleFile struct {
	// path has symlinks resolved, as Claude Code reports it.
	path string
	// linked is true when a symlink leads to the file.
	linked bool
}

// claudeRuleFiles lists the `.md` files under dir at any depth, by name.
// "All .md files are discovered recursively" and "The .claude/rules/
// directory supports symlinks" (code.claude.com/docs/en/memory). Claude Code
// itself loads the rules of a directory in no fixed order.
func claudeRuleFiles(dir string) ([]ruleFile, error) {
	var files []ruleFile
	visited := map[string]bool{}
	var walk func(path string, linked bool) error
	walk = func(path string, linked bool) error {
		resolved, err := filepath.EvalSymlinks(path)
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("resolve %s: %w", path, err)
		}
		if visited[resolved] {
			return nil
		}
		visited[resolved] = true
		info, err := os.Stat(resolved)
		if err != nil {
			return fmt.Errorf("stat %s: %w", resolved, err)
		}
		if !info.IsDir() {
			if strings.HasSuffix(path, ".md") {
				files = append(files, ruleFile{path: resolved, linked: linked})
			}
			return nil
		}
		entries, err := os.ReadDir(resolved)
		if err != nil {
			return fmt.Errorf("read %s: %w", resolved, err)
		}
		for _, e := range entries {
			if err := walk(filepath.Join(resolved, e.Name()), linked || e.Type()&fs.ModeSymlink != 0); err != nil {
				return err
			}
		}
		return nil
	}
	info, err := os.Lstat(dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
			return nil, nil
		}
		return nil, fmt.Errorf("stat %s: %w", dir, err)
	}
	return files, walk(dir, info.Mode()&fs.ModeSymlink != 0)
}

// isPathScoped reports whether a rule waits for matching files instead of
// loading at session start. Measured (ADR 0059): it does when `paths` holds
// a pattern other than `**`, and also when the frontmatter is not valid YAML
// but has a `paths` line. The docs say such a rule loads as if it had no
// `paths`.
func isPathScoped(rule []byte) bool {
	lines, _ := docmeta.ParseFrontmatter(rule)
	var meta struct {
		Paths any `yaml:"paths"`
	}
	if err := yaml.Unmarshal([]byte(strings.Join(lines, "\n")), &meta); err != nil {
		_, _, ok := docmeta.FrontmatterValue(lines, "paths")
		return ok
	}
	var patterns []any
	switch p := meta.Paths.(type) {
	case []any:
		patterns = p
	case string:
		for _, s := range strings.Split(p, ",") {
			patterns = append(patterns, s)
		}
	}
	for _, p := range patterns {
		if s, ok := p.(string); ok {
			if s = strings.TrimSpace(s); s != "" && s != "**" {
				return true
			}
		}
	}
	return false
}
