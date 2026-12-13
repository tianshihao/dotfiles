package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFixture(t *testing.T, root, name, contents string) {
	t.Helper()
	p := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestCleanLocalArtifacts(t *testing.T) {
	root := t.TempDir()
	artifacts := []string{
		"dotctl", "dotctl.exe", "dotctl.test.exe", "coverage.out",
		"cmd/dotctl/dotctl", "dist/dotctl-linux-amd64", "dist/SHA256SUMS",
	}
	keep := map[string]string{
		"go.mod":                          "module github.com/tianshihao/dotfiles\n",
		"cmd/dotctl/main.go":              "package main\n",
		"dotfiles.yaml":                   "apps: {}\n",
		"dist/notes":                      "personal notes",
		".config/nvim/init.lua":           "-- user config",
		".dotctl/state/app/baseline.json": "{}",
	}
	for _, name := range artifacts {
		writeFixture(t, root, name, "generated")
	}
	for name, data := range keep {
		writeFixture(t, root, name, data)
	}

	var preview bytes.Buffer
	if err := clean(root, true, &preview); err != nil {
		t.Fatal(err)
	}
	for _, name := range artifacts {
		if !strings.Contains(filepath.ToSlash(preview.String()), name) {
			t.Errorf("preview omitted %s", name)
		}
		if data, err := os.ReadFile(filepath.Join(root, name)); err != nil || string(data) != "generated" {
			t.Fatalf("preview changed %s: %v", name, err)
		}
	}

	for i := 0; i < 2; i++ {
		if err := clean(root, false, io.Discard); err != nil {
			t.Fatal(err)
		}
		for _, name := range artifacts {
			if _, err := os.Lstat(filepath.Join(root, name)); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("expected %s to be removed, got %v", name, err)
			}
		}
		for name, want := range keep {
			if data, err := os.ReadFile(filepath.Join(root, name)); err != nil || string(data) != want {
				t.Errorf("unexpected change to %s: %v", name, err)
			}
		}
	}
}

func TestRefuseDifferentModule(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "go.mod", "module example.org/unrelated\n")
	writeFixture(t, root, "cmd/dotctl/main.go", "package main\n")
	writeFixture(t, root, "dotfiles.yaml", "apps: {}\n")
	writeFixture(t, root, "dotctl", "must survive")
	if err := clean(root, false, io.Discard); err == nil {
		t.Fatal("clean accepted an unrelated module")
	}
	if data, err := os.ReadFile(filepath.Join(root, "dotctl")); err != nil || string(data) != "must survive" {
		t.Fatalf("changed an unrelated module: %v", err)
	}
}
