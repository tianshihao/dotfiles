// Package txn groups regular file changes into recoverable batches.
// Callers validate allowed roots and hold the application lock through each call.
package txn

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// Change uses nil for an absent file and []byte{} for an empty file.
type Change struct {
	Path          string
	Before, After []byte
}

type entry struct {
	Change
	Mode os.FileMode
}

type journal struct {
	ID        string
	Directory string
	Entries   []entry
}

const (
	pending  = ".pending"
	applied  = ".applied"
	reverted = ".reverted"
)

func pathKey(path string) string {
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		return strings.ToLower(path)
	}
	return path
}

func (j *journal) validate() error {
	seen := make(map[string]bool)
	dir := pathKey(j.Directory)
	for _, e := range j.Entries {
		if err := validatePath(e.Path); err != nil {
			return err
		}
		key := pathKey(e.Path)
		if key == dir || strings.HasPrefix(key, dir+string(filepath.Separator)) || seen[key] {
			return fmt.Errorf("duplicate or reserved transaction path: %s", e.Path)
		}
		seen[key] = true
		if e.Mode != e.Mode.Perm() {
			return fmt.Errorf("invalid mode for %s", e.Path)
		}
	}
	return nil
}

// Each batch gets a sequential number. State changes rename the journal,
// leaving the backup bytes and their integrity checksum untouched.
func history(stateDir string) (dir, latest, next string, err error) {
	if err = validatePath(stateDir); err != nil {
		return
	}
	dir = filepath.Join(stateDir, "txn")
	d, err := openDir(dir, true)
	if err != nil {
		return
	}
	defer d.Close()
	files, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var last int
	for _, f := range files {
		name := f.Name()
		if strings.HasPrefix(name, ".dotctl-") {
			continue
		}
		ext := filepath.Ext(name)
		id := strings.TrimSuffix(name, ext)
		n, parseErr := strconv.Atoi(id)
		if parseErr != nil || len(id) != 8 || n <= last || !f.Type().IsRegular() ||
			(ext != pending && ext != applied && ext != reverted) || (ext != reverted && strings.HasSuffix(latest, pending)) {
			return "", "", "", fmt.Errorf("unexpected transaction history at %s", filepath.Join(dir, name))
		}
		last = n
		if ext != reverted {
			latest = name
		}
	}
	next = fmt.Sprintf("%08d", last+1)
	return
}

func (j *journal) save() error {
	b, err := json.Marshal(j)
	if err != nil {
		return err
	}
	data := append(fmt.Appendf(nil, "%x\n", sha256.Sum256(b)), b...)
	return replace(Change{Path: filepath.Join(j.Directory, j.ID+pending), After: data}, 0600)
}

func load(dir, name string) (*journal, error) {
	path := filepath.Join(dir, name)
	data, _, err := read(path)
	if err != nil {
		return nil, err
	}
	sum, b, ok := bytes.Cut(data, []byte("\n"))
	var j journal
	if !ok || string(sum) != fmt.Sprintf("%x", sha256.Sum256(b)) || json.Unmarshal(b, &j) != nil ||
		j.ID+filepath.Ext(name) != name || j.Directory != dir || len(j.Entries) == 0 {
		return nil, fmt.Errorf("invalid transaction backup: %s", path)
	}
	return &j, j.validate()
}

func (j *journal) mark(from, to string) error {
	d, err := openDir(j.Directory, false)
	if err != nil {
		return err
	}
	defer d.Close()
	if err = rename(d, j.ID+from, j.ID+to); err != nil {
		return err
	}
	syncDir(d)
	return nil
}

func (j *journal) check(allowBefore bool) error {
	for _, e := range j.Entries {
		data, _, err := read(e.Path)
		if err != nil {
			return err
		}
		if !same(data, e.After) && !(allowBefore && same(data, e.Before)) {
			return fmt.Errorf("unexpected changes at %s", e.Path)
		}
	}
	return nil
}

// restore can resume after an interruption in either direction. Never
// overwrite a concurrent edit, even while recovering a failed verification.
func (j *journal) restore() error {
	var errs []error
	for i := len(j.Entries) - 1; i >= 0; i-- {
		e := j.Entries[i]
		data, _, err := read(e.Path)
		if err == nil && same(data, e.Before) {
			continue
		}
		if err == nil {
			err = replace(Change{e.Path, e.After, e.Before}, e.Mode)
		}
		if err != nil {
			errs = append(errs, err)
		}
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return j.mark(pending, reverted)
}

// Apply validates the entire plan, saves a journal, then writes in order.
// If verification fails or any write fails, prior writes are reversed.
// An empty plan produces no new backup.
func Apply(stateDir string, changes []Change, verify func() error) (string, error) {
	dir, latest, id, err := history(stateDir)
	if err != nil {
		return "", err
	}
	if strings.HasSuffix(latest, pending) {
		return "", fmt.Errorf("unfinished transaction %s: run rollback first", latest)
	}
	if latest != "" {
		if _, err := load(dir, latest); err != nil {
			return "", err
		}
	}
	j := journal{ID: id, Directory: dir}
	for _, c := range changes {
		j.Entries = append(j.Entries, entry{Change: c})
	}
	if err := j.validate(); err != nil {
		return "", err
	}
	plan := j.Entries
	j.Entries = nil
	for _, e := range plan {
		data, mode, err := read(e.Path)
		if err != nil {
			return "", err
		}
		if !same(e.Before, data) {
			return "", fmt.Errorf("stale plan for %s", e.Path)
		}
		if !same(e.Before, e.After) {
			e.Mode = mode
			j.Entries = append(j.Entries, e)
		}
	}
	if len(j.Entries) == 0 {
		if verify != nil {
			return "", verify()
		}
		return "", nil
	}
	if err := j.save(); err != nil {
		return "", err
	}
	for i, e := range j.Entries {
		if err = replace(e.Change, e.Mode); err != nil {
			j.Entries = j.Entries[:i]
			break
		}
	}
	if err == nil && verify != nil {
		err = verify()
	}
	if err == nil {
		err = j.check(false)
	}
	if err == nil {
		err = j.mark(pending, applied)
	}
	if err != nil {
		if undoErr := j.restore(); undoErr != nil {
			return id, fmt.Errorf("transaction %s failed, recovery incomplete: %w", id, errors.Join(err, undoErr))
		}
		return id, fmt.Errorf("transaction %s rolled back: %w", id, err)
	}
	return id, nil
}

// PreviewRollback returns the original paths without restoring any data.
func PreviewRollback(stateDir string) (string, []string, error) {
	dir, latest, _, err := history(stateDir)
	if err != nil {
		return "", nil, err
	}
	if latest == "" {
		return "", nil, errors.New("no transaction to roll back")
	}
	j, err := load(dir, latest)
	if err != nil {
		return "", nil, err
	}
	paths := make([]string, 0, len(j.Entries))
	for _, e := range j.Entries {
		paths = append(paths, e.Path)
	}
	return j.ID, paths, nil
}

// Rollback restores the most recent unreverted batch. Interrupted batches
// are recovered first. A later edit blocks the whole rollback.
func Rollback(stateDir string) (string, error) {
	dir, latest, _, err := history(stateDir)
	if err != nil {
		return "", err
	}
	if latest == "" {
		return "", errors.New("no transaction to roll back")
	}
	j, err := load(dir, latest)
	if err != nil {
		return "", err
	}
	resume := strings.HasSuffix(latest, pending)
	if err = j.check(resume); err != nil {
		return j.ID, err
	}
	if !resume {
		if err = j.mark(applied, pending); err != nil {
			return j.ID, err
		}
	}
	return j.ID, j.restore()
}
