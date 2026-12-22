package atomicfile

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func noTempFiles(t *testing.T, dir string) {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(dir, ".aikata-tmp-*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) > 0 {
		t.Errorf("temporary files left behind: %v", matches)
	}
}

func TestWrite_NewFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.md")
	if err := Write(dir, path, []byte("new\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := read(t, path); got != "new\n" {
		t.Errorf("content = %q", got)
	}
	noTempFiles(t, dir)
}

func TestWrite_ReplacesContent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.md")
	if err := os.WriteFile(path, []byte("a much longer old body\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Write(dir, path, []byte("short\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := read(t, path); got != "short\n" {
		t.Errorf("content = %q", got)
	}
	noTempFiles(t, dir)
}

func TestWrite_Permissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no POSIX permission bits")
	}
	dir := t.TempDir()
	fresh := filepath.Join(dir, "fresh.md")
	if err := Write(dir, fresh, []byte("x"), 0o640); err != nil {
		t.Fatal(err)
	}
	if info, _ := os.Stat(fresh); info.Mode().Perm() != 0o640 {
		t.Errorf("new file mode = %v, want 0640", info.Mode().Perm())
	}

	existing := filepath.Join(dir, "script.sh")
	if err := os.WriteFile(existing, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(existing, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Write(dir, existing, []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	if info, _ := os.Stat(existing); info.Mode().Perm() != 0o755 {
		t.Errorf("existing file mode = %v, want 0755 kept", info.Mode().Perm())
	}
}

func TestWrite_FollowsSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "shared.md")
	link := filepath.Join(dir, "AGENTS.md")
	if err := os.WriteFile(target, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("cannot create a symbolic link here: %v", err)
	}
	if err := Write(dir, link, []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(link)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("the link was replaced by a regular file")
	}
	if got := read(t, target); got != "new" {
		t.Errorf("target content = %q", got)
	}
}

func TestWrite_DanglingSymlinkFails(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "AGENTS.md")
	if err := os.Symlink(filepath.Join(dir, "missing.md"), link); err != nil {
		t.Skipf("cannot create a symbolic link here: %v", err)
	}
	if err := Write(dir, link, []byte("new"), 0o644); err == nil {
		t.Fatal("want an error for a link that points nowhere")
	}
	if _, err := os.Stat(filepath.Join(dir, "missing.md")); !os.IsNotExist(err) {
		t.Errorf("the missing target was created")
	}
}

// When the final rename fails, what was at path must be left as it was and
// the temporary file must be removed.
func TestWrite_FailureKeepsOldAndCleansUp(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "docs")
	if err := os.MkdirAll(filepath.Join(path, "child"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Write(dir, path, []byte("x"), 0o644); err == nil {
		t.Fatal("want an error when a directory is in the way")
	}
	if info, err := os.Stat(filepath.Join(path, "child")); err != nil || !info.IsDir() {
		t.Errorf("the directory in the way was changed: %v", err)
	}
	noTempFiles(t, dir)
}

// A link in the project must not make Write overwrite a file elsewhere.
func TestWrite_RefusesToLeaveRoot(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	victim := filepath.Join(outside, "victim")
	if err := os.WriteFile(victim, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(victim, filepath.Join(root, "manifest.yaml")); err != nil {
		t.Skipf("cannot create a symbolic link here: %v", err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "docs")); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"manifest.yaml", "docs/victim", "docs/new.md"} {
		if err := Write(root, filepath.Join(root, rel), []byte("x"), 0o644); err == nil {
			t.Errorf("%s: want an error for a path that leaves the root", rel)
		}
	}
	if got := read(t, victim); got != "keep" {
		t.Errorf("file outside the root changed: %q", got)
	}
	if _, err := os.Stat(filepath.Join(outside, "new.md")); !os.IsNotExist(err) {
		t.Errorf("a file was created outside the root")
	}
	noTempFiles(t, outside)
}

// A root that is itself reached through a link (as /tmp is on macOS) is fine.
func TestWrite_RootBehindLink(t *testing.T) {
	target := t.TempDir()
	link := filepath.Join(t.TempDir(), "project")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("cannot create a symbolic link here: %v", err)
	}
	if err := Write(link, filepath.Join(link, "a.md"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(target, "a.md")); got != "x" {
		t.Errorf("content = %q", got)
	}
}
