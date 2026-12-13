package syncer

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/gofrs/flock"
	"github.com/tianshihao/dotfiles/internal/txn"
)

var ErrBlocked = errors.New("conflicts: use the TUI or resolve <app> <path> --keep/--repo")
var ErrStale = errors.New("plan changed; review a new plan")

func (e Engine) locked(fn func() (string, error)) (string, error) {
	file := filepath.Join(e.Dir, "lock")
	if err := safePath(file); err != nil {
		return "", err
	}
	if err := os.MkdirAll(e.Dir, 0700); err != nil {
		return "", err
	}
	lock := flock.New(file)
	ok, err := lock.TryLock()
	if err != nil {
		return "", err
	}
	if !ok {
		return "", errors.New("another operation is in progress")
	}
	defer lock.Unlock()
	return fn()
}
func (e Engine) reviewed(id string) (*Plan, error) {
	p, err := e.Plan()
	if err == nil && p.ID != id {
		return nil, ErrStale
	}
	return p, err
}

// Resolve only records an intent bound to both hashes. It never changes a target.
func (e Engine) Resolve(id, k, choice string) error {
	_, err := e.locked(func() (string, error) {
		p, err := e.reviewed(id)
		if err != nil {
			return "", err
		}
		x, ok := p.entries[k]
		_, selected := p.state.Decisions[k]
		if !ok || (!selected && x.kind != "local" && x.kind != "conflict") {
			return "", fmt.Errorf("no conflict at %q", k)
		}
		if choice != "keep" && choice != "repo" {
			return "", errors.New("choose keep or repo")
		}
		p.state.Decisions[k] = decision{pair{Repo: digest(x.src), Local: digest(x.dst)}, choice}
		raw, err := json.MarshalIndent(p.state, "", "  ")
		if err != nil {
			return "", err
		}
		return txn.Apply(e.Dir, []txn.Change{{Path: e.stateFile(), Before: p.before, After: raw}}, nil)
	})
	return err
}

func (e Engine) Apply(id string) (string, error) {
	return e.locked(func() (string, error) {
		p, err := e.reviewed(id)
		if err != nil {
			return "", err
		}
		if p.Blocked {
			return "", ErrBlocked
		}
		if !p.Pending {
			return "", nil
		}
		if err = e.validateFiles(p.candidates()); err != nil {
			return "", err
		}
		changes, err := e.changes(p)
		if err != nil {
			return "", err
		}
		return txn.Apply(e.Dir, changes, e.Verify)
	})
}
func (e Engine) Rollback() (string, error) {
	return e.RollbackWithReview(nil)
}
func (e Engine) RollbackWithReview(review func(string, []string) error) (string, error) {
	return e.locked(func() (string, error) {
		id, paths, err := txn.PreviewRollback(e.Dir)
		if err != nil {
			return "", err
		}
		for _, p := range paths {
			if p == e.stateFile() {
				continue
			}
			rel, err := filepath.Rel(e.Rule.Source, p)
			if err == nil && filepath.IsLocal(rel) && included(e.Rule.Include, filepath.ToSlash(rel)) {
				continue
			}
			rel, err = filepath.Rel(e.Rule.Target, p)
			if err != nil || !filepath.IsLocal(rel) || !(e.Rule.Rename != "" && rel == e.Rule.Rename || e.Rule.Rename == "" && included(e.Rule.Include, filepath.ToSlash(rel))) {
				return "", fmt.Errorf("rollback path no longer managed: %s", p)
			}
			if e.Guard != nil {
				if err = e.Guard(p); err != nil {
					return "", err
				}
			}
		}
		if review != nil {
			if err = review(id, paths); err != nil {
				return "", err
			}
		}
		return txn.Rollback(e.Dir)
	})
}

// Check is an explicit diagnostic. File operations must work before the
// application or any newly declared plugins have been installed.
func (e Engine) Check() error {
	files, err := e.validatedSource()
	if err != nil || e.Rule.Check != "nvim" {
		return err
	}
	return checkNvim(files)
}

func (e Engine) validatedSource() (map[string][]byte, error) {
	p, err := e.Plan()
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{}
	for k, x := range p.entries {
		if x.src != nil {
			files[k] = x.src
		}
	}
	return files, e.validateFiles(files)
}

func (e Engine) Verify() error {
	p, err := e.Plan()
	if err != nil {
		return err
	}
	if p.Blocked {
		return ErrBlocked
	}
	for _, c := range p.Changes {
		if c.Kind != "keep" && c.Kind != "adopt" {
			return fmt.Errorf("not in sync: %s (%s)", c.Path, c.Kind)
		}
	}
	return e.validateFiles(p.candidates())
}

// Capture works on just one reviewed, managed regular file. It never
// interprets a missing local file as a request to delete a repository file.
func (e Engine) Capture(id, k string, write bool) (string, error) {
	run := func() (string, error) {
		p, err := e.reviewed(id)
		if err != nil {
			return "", err
		}
		x, ok := p.entries[k]
		if !ok || x.src == nil || x.dst == nil {
			return "", errors.New("capture requires an existing file on both sides")
		}
		if same(x.src, x.dst) {
			return "already equal", nil
		}
		if base, ok := p.state.Files[k]; ok && base.Repo != digest(x.src) {
			return "", errors.New("repository file has also changed; merge manually")
		}
		source := filepath.Join(e.Rule.Source, filepath.FromSlash(k))
		if !write {
			return fmt.Sprintf("%s -> %s (preview only; add --write %s to capture)", x.target, source, p.ID), nil
		}
		p.state.Files[k] = pair{Repo: digest(x.dst), Local: digest(x.dst)}
		delete(p.state.Decisions, k)
		raw, err := json.MarshalIndent(p.state, "", "  ")
		if err != nil {
			return "", err
		}
		return txn.Apply(e.Dir, []txn.Change{
			{Path: source, Before: x.src, After: x.dst},
			{Path: e.stateFile(), Before: p.before, After: raw},
		}, func() error {
			b, err := read(x.target)
			if err != nil {
				return err
			}
			if digest(b) != digest(x.dst) {
				return ErrStale
			}
			_, err = e.validatedSource()
			return err
		})
	}
	if write {
		return e.locked(run)
	}
	return run()
}
