package txn

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unicode/utf8"
)

func validatePath(path string) error {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || !utf8.ValidString(path) ||
		filepath.Dir(path) == path || (runtime.GOOS == "windows" && strings.Contains(path[len(filepath.VolumeName(path)):], ":")) {
		return fmt.Errorf("expected a clean absolute path: %q", path)
	}
	return nil
}

// Check the whole path, including junctions. Never create a directory through
// a symlink. Keep an open handle to the parent while replacing a file.
func openDir(dir string, create bool) (*os.Root, error) {
	volume := filepath.VolumeName(dir) + string(filepath.Separator)
	cur := volume
	for _, part := range strings.Split(dir[len(volume):], string(filepath.Separator)) {
		cur = filepath.Join(cur, part)
		info, err := os.Lstat(cur)
		if create && errors.Is(err, os.ErrNotExist) {
			if err := os.Mkdir(cur, 0700); err != nil && !errors.Is(err, os.ErrExist) {
				return nil, err
			}
			info, err = os.Lstat(cur)
		}
		if err != nil {
			return nil, err
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return nil, fmt.Errorf("not a plain directory: %s", cur)
		}
	}
	return os.OpenRoot(dir)
}

func readAt(dir *os.Root, name string) ([]byte, os.FileMode, error) {
	info, err := dir.Lstat(name)
	if errors.Is(err, os.ErrNotExist) {
		return nil, 0600, nil
	}
	if err != nil {
		return nil, 0, err
	}
	if !info.Mode().IsRegular() {
		return nil, 0, fmt.Errorf("not a regular file: %s", filepath.Join(dir.Name(), name))
	}
	data, err := dir.ReadFile(name)
	return data, info.Mode().Perm(), err
}

func read(path string) ([]byte, os.FileMode, error) {
	dir, err := openDir(filepath.Dir(path), false)
	if errors.Is(err, os.ErrNotExist) {
		return nil, 0600, nil
	}
	if err != nil {
		return nil, 0, err
	}
	defer dir.Close()
	return readAt(dir, filepath.Base(path))
}

func same(a, b []byte) bool {
	return (a == nil) == (b == nil) && bytes.Equal(a, b)
}

func syncDir(dir *os.Root) {
	// Directory fsync is unavailable on some platforms and filesystems.
	if f, err := dir.Open("."); err == nil {
		_ = f.Sync()
		_ = f.Close()
	}
}

func rename(dir *os.Root, from, to string) error {
	if runtime.GOOS != "windows" {
		return dir.Rename(from, to)
	}
	// Some Windows sandboxes reject handle-relative renames. Confirm that
	// the absolute parent is still the directory that we inspected.
	root, err := dir.Stat(".")
	if err != nil {
		return err
	}
	path, err := os.Lstat(dir.Name())
	if err != nil {
		return err
	}
	if !path.IsDir() || !os.SameFile(root, path) {
		return fmt.Errorf("parent directory changed: %s", dir.Name())
	}
	return os.Rename(filepath.Join(dir.Name(), from), filepath.Join(dir.Name(), to))
}

// Use a sibling temporary file even when the journal and target are on
// different volumes. Compare again immediately before the actual mutation.
func replace(c Change, mode os.FileMode) error {
	dir, err := openDir(filepath.Dir(c.Path), c.After != nil)
	if err != nil {
		return err
	}
	defer dir.Close()
	name := filepath.Base(c.Path)
	tmp := ".dotctl-" + rand.Text()
	if c.After != nil {
		f, err := dir.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return err
		}
		defer dir.Remove(tmp)
		_, err = f.Write(c.After)
		if err == nil {
			err = f.Chmod(mode)
		}
		if err == nil {
			err = f.Sync()
		}
		err = errors.Join(err, f.Close())
		if err != nil {
			return err
		}
	}
	now, _, err := readAt(dir, name)
	if err != nil {
		return err
	}
	if !same(now, c.Before) {
		return fmt.Errorf("changed during operation: %s", c.Path)
	}
	if c.After == nil {
		err = dir.Remove(name)
	} else {
		err = rename(dir, tmp, name)
	}
	if err == nil {
		syncDir(dir)
	}
	return err
}
