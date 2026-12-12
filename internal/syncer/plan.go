// Package syncer compares the working tree, the host, and the last applied state.
// A plan is immutable from the caller's point of view and contains no file data in JSON.
package syncer

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/tianshihao/dotfiles/internal/config"
	"github.com/tianshihao/dotfiles/internal/txn"
)

type Engine struct {
	Name  string
	Rule  config.App
	Dir   string
	Guard func(string) error
}
type Change struct {
	Path   string `json:"path"`
	Kind   string `json:"kind"`
	Detail string `json:"detail,omitempty"`
}
type Plan struct {
	App       string   `json:"app"`
	ID        string   `json:"id"`
	Source    string   `json:"source"`
	Target    string   `json:"target"`
	Blocked   bool     `json:"blocked"`
	Pending   bool     `json:"pending"`
	Changes   []Change `json:"changes"`
	Unchanged int      `json:"unchanged"`
	entries   map[string]entry
	state     state
	before    []byte
}
type pair struct {
	Repo, Local string
	Exception   bool
}
type decision struct {
	Hashes pair
	Choice string
}
type state struct {
	Version                int
	Source, Target, Rename string
	Files                  map[string]pair
	Decisions              map[string]decision
}
type entry struct {
	src, dst     []byte
	target, kind string
}

func digest(b []byte) string {
	if b == nil {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256(b))
}
func (e Engine) stateFile() string { return filepath.Join(e.Dir, "baseline.json") }
func (e Engine) load() (state, []byte, error) {
	a := e.Rule
	s := state{1, a.Source, a.Target, a.Rename, map[string]pair{}, map[string]decision{}}
	raw, err := read(e.stateFile())
	if err != nil || raw == nil {
		return s, nil, err
	}
	var saved state
	if err = json.Unmarshal(raw, &saved); err != nil {
		return s, nil, fmt.Errorf("invalid baseline: %w", err)
	}
	if saved.Version != 1 || saved.Files == nil || saved.Decisions == nil || s.Source != saved.Source || s.Target != saved.Target || s.Rename != saved.Rename {
		return s, nil, errors.New("invalid baseline or changed mapping; review state at " + e.Dir)
	}
	return saved, raw, nil
}
func safePath(p string) error {
	for {
		st, err := os.Lstat(p)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if err == nil && (st.Mode()&fs.ModeSymlink != 0 || st.Mode()&fs.ModeIrregular != 0) {
			return fmt.Errorf("refusing linked or irregular path: %s", p)
		}
		parent := filepath.Dir(p)
		if parent == p {
			return nil
		}
		p = parent
	}
}
func read(p string) ([]byte, error) {
	if err := safePath(p); err != nil {
		return nil, err
	}
	st, err := os.Lstat(p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() || st.Size() > 16<<20 {
		return nil, fmt.Errorf("expected a regular file up to 16 MiB: %s", p)
	}
	return os.ReadFile(p)
}

// Enumerate only matching path segments. Never walk an entire home directory.
func collect(root string, patterns []string) (map[string]bool, error) {
	out := map[string]bool{}
	if err := safePath(root); err != nil {
		return nil, err
	}
	var visit func(string, []string) error
	visit = func(rel string, parts []string) error {
		dir := filepath.Join(root, filepath.FromSlash(rel))
		if len(parts) == 0 {
			if !fs.ValidPath(rel) || !filepath.IsLocal(rel) || strings.ContainsAny(rel, "\\:\r\n\x1b") {
				return fmt.Errorf("unsafe file name %q", rel)
			}
			out[rel] = true
			return nil
		}
		if !strings.ContainsAny(parts[0], "*?[") {
			p := path.Join(rel, parts[0])
			info, err := os.Lstat(filepath.Join(root, filepath.FromSlash(p)))
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			if err != nil {
				return err
			}
			if info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
				return fmt.Errorf("unsafe path: %s", p)
			}
			return visit(p, parts[1:])
		}
		entries, err := os.ReadDir(dir)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		for _, d := range entries {
			if ok, _ := path.Match(parts[0], d.Name()); !ok {
				continue
			}
			if d.Type()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
				return fmt.Errorf("unsafe path: %s", d.Name())
			}
			if err := visit(path.Join(rel, d.Name()), parts[1:]); err != nil {
				return err
			}
		}
		return nil
	}
	for _, p := range patterns {
		if err := visit("", strings.Split(p, "/")); err != nil {
			return nil, err
		}
	}
	return out, nil
}
func included(patterns []string, k string) bool {
	for _, p := range patterns {
		if ok, _ := path.Match(p, k); ok {
			return true
		}
	}
	return false
}
func same(a, b []byte) bool {
	if (a == nil) != (b == nil) {
		return false
	}
	if bytes.Equal(a, b) {
		return true
	}
	if bytes.IndexByte(a, 0) >= 0 || bytes.IndexByte(b, 0) >= 0 {
		return false
	}
	return bytes.Equal(bytes.ReplaceAll(a, []byte("\r\n"), []byte("\n")), bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")))
}
func classify(x entry, base pair, tracked bool, d decision) (string, string) {
	h := pair{Repo: digest(x.src), Local: digest(x.dst)}
	if d.Choice != "" {
		if d.Hashes != h {
			return "conflict", "Stale choice. Review again."
		}
		if d.Choice == "keep" {
			return "selected", "Keep local version (selected)"
		}
		if d.Choice != "repo" {
			return "conflict", "Invalid choice"
		}
		if x.src == nil {
			return "delete", "Use repo (selected)"
		}
		if x.dst == nil {
			return "create", "Use repo (selected)"
		}
		return "update", "Use repo (selected)"
	}
	if tracked && base.Local == h.Local && base.Repo == h.Repo {
		if !same(x.src, x.dst) {
			return "keep", "Local exception"
		}
		return "", ""
	}
	if same(x.src, x.dst) {
		return "adopt", "Matching content"
	}
	if !tracked {
		if x.src == nil {
			return "keep", "Unmanaged local file"
		}
		if x.dst == nil {
			return "create", ""
		}
		return "conflict", "First sync: both files exist"
	}
	if h.Repo == base.Repo {
		return "local", "Changed on this machine"
	}
	if h.Local != base.Local {
		return "conflict", "Changed on both sides"
	}
	if base.Exception {
		return "conflict", "Repository changed since a local exception"
	}
	if x.src == nil {
		return "delete", "Previously deployed"
	}
	if x.dst == nil {
		return "create", ""
	}
	return "update", ""
}
func lockDetail(a, b []byte) string {
	var x, y map[string]json.RawMessage
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return ""
	}
	var keys []string
	for k, v := range x {
		if !bytes.Equal(v, y[k]) {
			keys = append(keys, k)
		}
	}
	for k := range y {
		if _, ok := x[k]; !ok {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	return strings.Join(keys, ", ")
}

func (e Engine) Plan() (*Plan, error) {
	s, raw, err := e.load()
	if err != nil {
		return nil, err
	}
	a := e.Rule
	files, err := collect(a.Source, a.Include)
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("%s: no source files matched, refusing empty deployment", a.Source)
	}
	if a.Rename == "" {
		local, err := collect(a.Target, a.Include)
		if err != nil {
			return nil, err
		}
		for k := range local {
			files[k] = true
		}
	}
	for k := range s.Files {
		if included(a.Include, k) && fs.ValidPath(k) && filepath.IsLocal(k) && !strings.ContainsAny(k, "\\:") {
			files[k] = true
		}
	}
	var names []string
	for k := range files {
		names = append(names, k)
	}
	slices.Sort(names)
	p := &Plan{App: e.Name, Source: a.Source, Target: a.Target, Changes: []Change{}, entries: map[string]entry{}, state: s, before: raw}
	if a.Single {
		p.Source = filepath.Join(a.Source, a.Include[0])
		file := a.Include[0]
		if a.Rename != "" {
			file = a.Rename
		}
		p.Target = filepath.Join(a.Target, file)
	}
	hashes := map[string]pair{}
	seen := map[string]bool{}
	for _, k := range names {
		target := k
		if a.Rename != "" {
			target = a.Rename
		}
		srcPath := filepath.Join(a.Source, filepath.FromSlash(k))
		dstPath := filepath.Join(a.Target, filepath.FromSlash(target))
		if e.Guard != nil {
			if err := e.Guard(dstPath); err != nil {
				return nil, err
			}
		}
		key := strings.ToLower(dstPath)
		if seen[key] || strings.EqualFold(srcPath, dstPath) {
			return nil, fmt.Errorf("path collision: %s", dstPath)
		}
		seen[key] = true
		src, err := read(srcPath)
		if err != nil {
			return nil, err
		}
		dst, err := read(dstPath)
		if err != nil {
			return nil, err
		}
		hashes[k] = pair{Repo: digest(src), Local: digest(dst)}
		x := entry{src, dst, dstPath, ""}
		base, tracked := s.Files[k]
		kind, detail := classify(x, base, tracked, s.Decisions[k])
		x.kind = kind
		p.entries[k] = x
		if kind == "" {
			p.Unchanged++
			continue
		}
		if kind == "conflict" || kind == "local" {
			p.Blocked = true
			if k == "lazy-lock.json" {
				if diff := lockDetail(src, dst); diff != "" {
					detail += ": " + diff
				}
			}
		} else if kind != "keep" {
			p.Pending = true
		}
		p.Changes = append(p.Changes, Change{k, kind, detail})
	}
	fingerprint, _ := json.Marshal([]any{e.Name, a, digest(raw), hashes})
	p.ID = digest(fingerprint)[:20]
	return p, nil
}

func (p *Plan) candidates() map[string][]byte {
	files := map[string][]byte{}
	for k, x := range p.entries {
		data := x.src
		if x.kind == "selected" || x.kind == "keep" || x.kind == "adopt" || x.kind == "" {
			data = x.dst
		}
		if data != nil {
			files[k] = data
		}
	}
	return files
}

func (e Engine) changes(p *Plan) ([]txn.Change, error) {
	var out []txn.Change
	s := p.state
	for _, c := range p.Changes {
		x := p.entries[c.Path]
		switch c.Kind {
		case "keep":
			continue
		case "create", "update", "delete":
			out = append(out, txn.Change{Path: x.target, Before: x.dst, After: x.src})
			x.dst = x.src
		case "adopt", "selected":
		default:
			return nil, errors.New("unresolved changes")
		}
		delete(s.Decisions, c.Path)
		if x.src == nil && x.dst == nil {
			delete(s.Files, c.Path)
		} else {
			s.Files[c.Path] = pair{Repo: digest(x.src), Local: digest(x.dst), Exception: c.Kind == "selected"}
		}
	}
	raw, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(out, txn.Change{Path: e.stateFile(), Before: p.before, After: raw}), nil
}
