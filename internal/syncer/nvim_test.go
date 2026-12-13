package syncer_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/tianshihao/dotfiles/internal/syncer"
)

func TestNvimSyncWithoutExecutable(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	e := fixture(t)
	e.Rule.Check = "nvim"
	src, dst := e.Rule.Source, e.Rule.Target
	const original, edited = "vim.opt.number = true\n", "vim.opt.number = false\n"
	put(t, src, "init.lua", original)

	apply(t, e)
	content(t, dst, "init.lua", original)
	if err := e.Check(); err == nil || !strings.Contains(err.Error(), "nvim") {
		t.Fatalf("explicit check should report missing nvim, got %v", err)
	}

	put(t, dst, "init.lua", edited)
	p := plan(t, e)
	change(t, p, "init.lua", "local")
	if err := e.Verify(); !errors.Is(err, syncer.ErrBlocked) {
		t.Fatalf("expected local change to block verification, got %v", err)
	}
	id, err := e.Capture(p.ID, "init.lua", true)
	if err != nil || id == "" {
		t.Fatalf("capture: %q, %v", id, err)
	}
	content(t, src, "init.lua", edited)
	if err := e.Verify(); err != nil {
		t.Fatal(err)
	}
	if actual, err := e.Rollback(); err != nil || actual != id {
		t.Fatalf("rollback: %q, %v", actual, err)
	}
	content(t, src, "init.lua", original)
	content(t, dst, "init.lua", edited)
}

func TestNvimApplyStillChecksFiles(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	e := fixture(t)
	e.Rule.Check = "nvim"
	e.Rule.Include = append(e.Rule.Include, "lazy-lock.json")
	put(t, e.Rule.Source, "lazy-lock.json", "{")
	if _, err := e.Apply(plan(t, e).ID); err == nil || !strings.Contains(err.Error(), "missing init.lua") {
		t.Fatalf("expected missing init.lua, got %v", err)
	}
	put(t, e.Rule.Source, "init.lua", "require('config.lazy')")
	if _, err := e.Apply(plan(t, e).ID); err == nil || !strings.Contains(err.Error(), "invalid lazy-lock.json") {
		t.Fatalf("expected invalid lockfile, got %v", err)
	}
	absent(t, e.Rule.Target, "init.lua")
	absent(t, e.Rule.Target, "lazy-lock.json")
}
