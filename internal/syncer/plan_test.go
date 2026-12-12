package syncer_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/tianshihao/dotfiles/internal/config"
	"github.com/tianshihao/dotfiles/internal/syncer"
)

func fixture(t *testing.T) syncer.Engine {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return syncer.Engine{
		Name: "editor",
		Dir:  filepath.Join(root, "state"),
		Rule: config.App{
			Source:  filepath.Join(root, "repo"),
			Target:  filepath.Join(root, "local"),
			Include: []string{"init.lua", "lua/*.lua"},
		},
	}
}

func put(t *testing.T, root, key, data string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(key))
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}

func content(t *testing.T, root, key, want string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(key)))
	if err != nil || string(b) != want {
		t.Fatalf("read %s: %q, %v; want %q", key, b, err, want)
	}
}

func absent(t *testing.T, root, key string) {
	t.Helper()
	if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(key))); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected %s absent, got %v", key, err)
	}
}

func plan(t *testing.T, e syncer.Engine) *syncer.Plan {
	t.Helper()
	p, err := e.Plan()
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func change(t *testing.T, p *syncer.Plan, key, kind string) {
	t.Helper()
	for _, c := range p.Changes {
		if c.Path == key && c.Kind == kind {
			return
		}
	}
	t.Fatalf("expected %s at %s, got %+v", kind, key, p.Changes)
}

func apply(t *testing.T, e syncer.Engine) string {
	t.Helper()
	p := plan(t, e)
	if p.Blocked || !p.Pending {
		t.Fatalf("expected actionable plan: %+v", p.Changes)
	}
	id, err := e.Apply(p.ID)
	if err != nil || id == "" {
		t.Fatalf("apply: %q, %v", id, err)
	}
	if err := e.Verify(); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestApplyAndRollback(t *testing.T) {
	e := fixture(t)
	src, dst := e.Rule.Source, e.Rule.Target
	put(t, src, "init.lua", "one\r\n")
	put(t, dst, "init.lua", "one\n")
	put(t, src, "lua/plugin.lua", "")
	put(t, src, "private.txt", "ignored")
	first := plan(t, e)
	change(t, first, "init.lua", "adopt")
	change(t, first, "lua/plugin.lua", "create")
	absent(t, dst, "lua/plugin.lua")
	absent(t, e.Dir, "baseline.json")
	apply(t, e)
	content(t, dst, "init.lua", "one\n")
	content(t, dst, "lua/plugin.lua", "")
	absent(t, dst, "private.txt")
	clean := plan(t, e)
	if clean.Blocked || clean.Pending || clean.Unchanged != 2 {
		t.Fatalf("not clean: %+v", clean)
	}
	if id, err := e.Apply(clean.ID); id != "" || err != nil {
		t.Fatalf("repeat apply: %q, %v", id, err)
	}

	// An EOL-only initial difference must not turn into a local exception.
	put(t, src, "init.lua", "two\n")
	update := plan(t, e)
	change(t, update, "init.lua", "update")
	id := apply(t, e)
	content(t, dst, "init.lua", "two\n")
	if actual, err := e.Rollback(); err != nil || actual != id {
		t.Fatalf("rollback: %q, %v", actual, err)
	}
	content(t, dst, "init.lua", "one\n")
	if p := plan(t, e); p.ID != update.ID {
		t.Fatalf("rollback did not restore baseline: %+v", p.Changes)
	}
}

func TestBlockedBatchAndChoices(t *testing.T) {
	e := fixture(t)
	src, dst := e.Rule.Source, e.Rule.Target
	put(t, src, "init.lua", "repo")
	put(t, dst, "init.lua", "local")
	put(t, src, "lua/plugin.lua", "new")
	first := plan(t, e)
	change(t, first, "init.lua", "conflict")
	if !first.Blocked {
		t.Fatal("first contact was not blocked")
	}
	if _, err := e.Apply(first.ID); !errors.Is(err, syncer.ErrBlocked) {
		t.Fatalf("expected blocked, got %v", err)
	}
	absent(t, dst, "lua/plugin.lua")
	content(t, dst, "init.lua", "local")
	if err := e.Resolve(first.ID, "init.lua", "keep"); err != nil {
		t.Fatal(err)
	}
	apply(t, e)
	content(t, dst, "init.lua", "local")
	content(t, dst, "lua/plugin.lua", "new")
	if p := plan(t, e); p.Pending || p.Blocked {
		t.Fatalf("exception not recorded: %+v", p.Changes)
	}

	put(t, src, "init.lua", "new repo")
	p := plan(t, e)
	change(t, p, "init.lua", "conflict")
	if err := e.Resolve(p.ID, "init.lua", "repo"); err != nil {
		t.Fatal(err)
	}
	content(t, dst, "init.lua", "local")
	selected := plan(t, e)
	put(t, dst, "init.lua", "edited after review")
	if _, err := e.Apply(selected.ID); !errors.Is(err, syncer.ErrStale) {
		t.Fatalf("stale plan: %v", err)
	}
	stale := plan(t, e)
	if !stale.Blocked {
		t.Fatalf("stale decision reused: %+v", stale.Changes)
	}
	if err := e.Resolve(stale.ID, "init.lua", "repo"); err != nil {
		t.Fatal(err)
	}
	apply(t, e)
	content(t, dst, "init.lua", "new repo")
}

func TestManagedDeletion(t *testing.T) {
	e := fixture(t)
	src, dst := e.Rule.Source, e.Rule.Target
	put(t, src, "init.lua", "editor")
	put(t, src, "lua/plugin.lua", "plugin")
	put(t, dst, "lua/private.lua", "unmanaged")
	apply(t, e)
	if err := os.Remove(filepath.Join(src, "lua", "plugin.lua")); err != nil {
		t.Fatal(err)
	}
	change(t, plan(t, e), "lua/plugin.lua", "delete")
	apply(t, e)
	absent(t, dst, "lua/plugin.lua")
	content(t, dst, "lua/private.lua", "unmanaged")
	if _, err := e.Rollback(); err != nil {
		t.Fatal(err)
	}
	content(t, dst, "lua/plugin.lua", "plugin")
	put(t, dst, "lua/plugin.lua", "changed")
	p := plan(t, e)
	change(t, p, "lua/plugin.lua", "conflict")
	if _, err := e.Apply(p.ID); !errors.Is(err, syncer.ErrBlocked) {
		t.Fatalf("expected protected deletion, got %v", err)
	}
	content(t, dst, "lua/plugin.lua", "changed")
}

func TestSingleFileCapture(t *testing.T) {
	e := fixture(t)
	src, dst := e.Rule.Source, e.Rule.Target
	put(t, src, "init.lua", "old")
	put(t, src, "lua/plugin.lua", "other")
	apply(t, e)
	put(t, dst, "init.lua", "edited")
	put(t, dst, "lua/plugin.lua", "ignore me")
	p := plan(t, e)
	change(t, p, "init.lua", "local")
	if !p.Blocked {
		t.Fatal("local edits must block apply")
	}
	if _, err := e.Capture(p.ID, "init.lua", false); err != nil {
		t.Fatal(err)
	}
	content(t, src, "init.lua", "old")
	if _, err := e.Capture(p.ID, "init.lua", true); err != nil {
		t.Fatal(err)
	}
	content(t, src, "init.lua", "edited")
	content(t, src, "lua/plugin.lua", "other")
	if _, err := e.Rollback(); err != nil {
		t.Fatal(err)
	}
	content(t, src, "init.lua", "old")
	content(t, dst, "init.lua", "edited")
	if q := plan(t, e); q.ID != p.ID {
		t.Fatalf("capture rollback lost baseline: %+v", q.Changes)
	}
	put(t, src, "init.lua", "changed upstream")
	if _, err := e.Capture(plan(t, e).ID, "init.lua", true); err == nil {
		t.Fatal("capture overwrote a concurrent repo edit")
	}
	content(t, src, "init.lua", "changed upstream")
}
