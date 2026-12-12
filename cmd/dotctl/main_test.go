package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tianshihao/dotfiles/internal/syncer"
)

func TestMappingBoundaries(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(root, "repo")
	if err = os.Mkdir(repo, 0700); err != nil {
		t.Fatal(err)
	}
	yaml := filepath.Join(repo, "dotfiles.yaml")
	state := filepath.Join(root, "state")
	t.Setenv("DOTCTL_CONFIG", yaml)
	t.Setenv("DOTCTL_HOME", state)
	a := filepath.Join(root, "one")
	b := filepath.Join(root, "two")
	t.Setenv("DOTCTL_TARGET_FIRST", a)
	t.Setenv("DOTCTL_TARGET_SECOND", a)
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(repo, "source"), "repo")
	write(yaml, "apps:\n  first: {source: source, target: ~/a}\n  second: {source: source, target: ~/b}\n")
	if err := run([]string{"plan", "first"}); err == nil || !strings.Contains(err.Error(), "both manage") {
		t.Fatalf("overlap: %v", err)
	}
	t.Setenv("DOTCTL_TARGET_SECOND", b)
	for _, target := range []string{filepath.Join(repo, "other"), filepath.Join(state, "stolen")} {
		t.Setenv("DOTCTL_TARGET_FIRST", target)
		if err := run([]string{"plan", "first"}); err == nil || !strings.Contains(err.Error(), "inside repository or state") {
			t.Fatalf("reserved area: %v", err)
		}
	}
	t.Setenv("DOTCTL_TARGET_FIRST", a)
	write(a, "local")
	if err := run([]string{"plan", "first", "--json"}); !errors.Is(err, syncer.ErrBlocked) {
		t.Fatal(err)
	}
	if err := run([]string{"capture", "first", "source", "--write", "stale"}); !errors.Is(err, syncer.ErrStale) {
		t.Fatal(err)
	}
	if err := run([]string{"resolve", "first", "source", "--keep"}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DOTCTL_TARGET_FIRST", filepath.Join(root, "new"))
	if err := run([]string{"rollback", "first"}); err == nil || !strings.Contains(err.Error(), "no transaction") {
		t.Fatalf("unexpected rollback: %v", err)
	}
}
