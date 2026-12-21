package generate

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shigindo-inc/aikata/internal/config"
)

func claudeAndCursor() config.AikataYaml {
	cfg := config.Default("samplekata", "en")
	cfg.AITools = []string{"claude", "cursor"}
	return cfg
}

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func assertContent(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("%s changed:\n got %q\nwant %q", path, got, want)
	}
}

func symlink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks are not available: %v", err)
	}
}

func assertRefused(t *testing.T, dir string, names ...string) {
	t.Helper()
	_, err := Run(Context{TargetDir: dir, Project: claudeAndCursor(), Clock: fixedClock()})
	if !errors.Is(err, ErrNotOwned) {
		t.Fatalf("Run error = %v, want ErrNotOwned", err)
	}
	for _, name := range names {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error does not name %s: %v", name, err)
		}
	}
}

func TestRun_KeepsHandwrittenFiles(t *testing.T) {
	const rules = "# My rules\n\nRun `aikata generate` after editing AGENTS.md.\n"
	for _, rel := range []string{"CLAUDE.md", ".cursor/rules/main.mdc"} {
		t.Run(rel, func(t *testing.T) {
			dir := t.TempDir()
			seedAgentsMD(t, dir)
			write(t, filepath.Join(dir, filepath.FromSlash(rel)), rules)

			assertRefused(t, dir, rel)

			assertContent(t, filepath.Join(dir, filepath.FromSlash(rel)), rules)
			for _, other := range []string{"CLAUDE.md", ".cursor/rules/main.mdc"} {
				if other == rel {
					continue
				}
				if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(other))); !os.IsNotExist(err) {
					t.Errorf("%s was written although %s blocked the run", other, rel)
				}
			}
		})
	}
}

func TestRun_NamesEveryBlockedFile(t *testing.T) {
	dir := t.TempDir()
	seedAgentsMD(t, dir)
	write(t, filepath.Join(dir, "CLAUDE.md"), "mine\n")
	write(t, filepath.Join(dir, ".cursor", "rules", "main.mdc"), "mine\n")
	assertRefused(t, dir, "CLAUDE.md", ".cursor/rules/main.mdc")
}

func TestRun_DoesNotWriteThroughSymlinkToAgentsMD(t *testing.T) {
	dir := t.TempDir()
	seedAgentsMD(t, dir)
	symlink(t, "AGENTS.md", filepath.Join(dir, "CLAUDE.md"))
	assertRefused(t, dir, "CLAUDE.md")
	assertContent(t, filepath.Join(dir, "AGENTS.md"), "# AGENTS\n")
}

func TestRun_DoesNotWriteThroughSymlinkedDirectory(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	seedAgentsMD(t, dir)
	symlink(t, outside, filepath.Join(dir, ".cursor"))
	assertRefused(t, dir, ".cursor")
	entries, err := os.ReadDir(outside)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("generate wrote outside the project: %v", entries)
	}
}

// Every provider and language must render a file that the next run
// recognizes, or generate would refuse its own output.
func TestRun_ReplacesItsOwnOutput(t *testing.T) {
	for _, lang := range []string{"en", "ja"} {
		t.Run(lang, func(t *testing.T) {
			dir := t.TempDir()
			seedAgentsMD(t, dir)
			cfg := claudeAndCursor()
			cfg.AITools = KnownTools()
			cfg.Project.Lang = lang
			ctx := Context{TargetDir: dir, Project: cfg, Clock: fixedClock()}
			for i := 0; i < 2; i++ {
				if _, err := Run(ctx); err != nil {
					t.Fatalf("run %d: %v", i+1, err)
				}
			}
		})
	}
}

// The openings of CLAUDE.md as released before v0.15.2.
func TestRun_ReplacesOutputOfOlderVersions(t *testing.T) {
	for lang, old := range map[string]string{
		"en": "# CLAUDE.md\n\nThis file is **generated** by `aikata generate` from\n" +
			"[`AGENTS.md`](./AGENTS.md). The canonical source is `AGENTS.md` —\nread that file in full.\n",
		"ja": "# CLAUDE.md\n\nこのファイルは [`AGENTS.md`](./AGENTS.md) から `aikata generate` で\n" +
			"**生成**されています。規範ソースは `AGENTS.md` — 全文を読んでください。\n",
	} {
		t.Run(lang, func(t *testing.T) {
			dir := t.TempDir()
			seedAgentsMD(t, dir)
			write(t, filepath.Join(dir, "CLAUDE.md"), old)
			if _, err := Run(Context{TargetDir: dir, Project: claudeAndCursor(), Clock: fixedClock()}); err != nil {
				t.Fatalf("Run: %v", err)
			}
			body, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(body), "\n@AGENTS.md\n") {
				t.Errorf("old output was not replaced:\n%s", body)
			}
		})
	}
}
