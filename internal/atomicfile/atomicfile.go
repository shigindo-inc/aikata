// Package atomicfile replaces files so that nobody sees one half written.
//
// A plain os.WriteFile truncates the file first and then writes it. If the
// process stops in between (a crash, Ctrl-C, a full disk), the user's
// document is left empty or cut short. aikata writes documents the user
// owns, so every write of a project file goes through Write.
package atomicfile

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Write replaces the file at path with data. It writes a temporary file in
// the same directory and renames it over path, so path holds either the old
// content or the new content, never part of it.
//
// An existing file keeps its permission bits; a new file gets perm. When
// path is a symbolic link, the file it points to is replaced and the link
// stays, as with os.WriteFile. A link that points nowhere is an error.
//
// root is the directory aikata works in. Write refuses a path whose real
// location, after every link in it is followed, is outside root: a cloned
// repository must not be able to make aikata overwrite a file elsewhere on
// the machine through a link.
func Write(root, path string, data []byte, perm fs.FileMode) error {
	target, mode, err := resolve(root, path, perm)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(target), ".aikata-tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	// After a successful rename the temporary file is gone and this is a no-op.
	defer func() { _ = os.Remove(tmpPath) }()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	// Without Sync, a crash shortly after the rename can leave an empty file
	// under the new name on some file systems.
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpPath, mode); err != nil {
		return err
	}
	return os.Rename(tmpPath, target)
}

// resolve returns the file to replace and the permission bits it should get.
func resolve(root, path string, perm fs.FileMode) (string, fs.FileMode, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return "", 0, err
	}
	if path, err = filepath.Abs(path); err != nil {
		return "", 0, err
	}
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", 0, err
	}
	info, err := os.Lstat(path)
	switch {
	case os.IsNotExist(err):
		// The parent directory exists (callers create it), so its real
		// location decides where the new file lands.
		dir, err := filepath.EvalSymlinks(filepath.Dir(path))
		if err != nil {
			return "", 0, err
		}
		if err := inside(realRoot, dir, path); err != nil {
			return "", 0, err
		}
		return filepath.Join(dir, filepath.Base(path)), perm, nil
	case err != nil:
		return "", 0, err
	}
	target, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", 0, fmt.Errorf("%s is a symbolic link that cannot be followed: %w", path, err)
	}
	if err := inside(realRoot, target, path); err != nil {
		return "", 0, err
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		if info, err = os.Stat(target); err != nil {
			return "", 0, err
		}
	}
	return target, info.Mode().Perm(), nil
}

// inside reports an error when resolved, the real location of path, is not
// under realRoot.
func inside(realRoot, resolved, path string) error {
	rel, err := filepath.Rel(realRoot, resolved)
	if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel) {
		return nil
	}
	return fmt.Errorf("%s leads to %s, which is outside %s; refusing to write there", path, resolved, realRoot)
}
