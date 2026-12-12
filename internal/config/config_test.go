package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestLoadByManifestPath(t *testing.T) {
	repo := t.TempDir()
	name := filepath.Join(repo, "config.yaml")
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	const fixture = `apps:
  my-editor:
    source: .config/editor
    target: ~/my editor
    include: ["*.lua", "lua/config/*.lua"]
    check: nvim
  simple:
    source: .vimrc
    target: ~/_vimrc
`
	if err := os.WriteFile(name, []byte(fixture), 0600); err != nil {
		t.Fatal(err)
	}
	c, err := Load(name)
	if err != nil {
		t.Fatal(err)
	}
	a := c.Apps["my-editor"]
	if a.Source != filepath.Join(repo, ".config", "editor") || a.Target != filepath.Join(home, "my editor") || len(a.Include) != 2 || a.Check != "nvim" {
		t.Fatalf("unexpected directory rule: %+v", a)
	}
	b := c.Apps["simple"]
	if b.Source != repo || b.Target != home || len(b.Include) != 1 || b.Include[0] != ".vimrc" || b.Rename != "_vimrc" {
		t.Fatalf("unexpected file rule: %+v", b)
	}
	t.Setenv("DOTCTL_TARGET_MY_EDITOR", filepath.Join(home, "custom"))
	c, err = Load(name)
	if err != nil || c.Apps["my-editor"].Target != filepath.Join(home, "custom") {
		t.Fatalf("override: %+v, %v", c, err)
	}
}

func TestPlatformAndSandboxResolution(t *testing.T) {
	home := t.TempDir()
	t.Setenv("LOCALAPPDATA", filepath.Join(home, "Packages", "AC", "#!sandbox.123"))
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("NVIM_APPNAME", "")
	const fixture = `apps:
  editor:
    source: cfg
    target: ${NVIM_CONFIG}
    include: [init.lua]
  console:
    source: myrc
    target: ~/.myrc
    windows:
      target: ${LOCALAPPDATA}/_myrc
  mac:
    platforms: [darwin]
    source: mac.json
    target: ~/mac.json
`
	for _, platform := range []string{"windows", "linux", "darwin"} {
		c, err := decode(strings.NewReader(fixture), home, home, platform)
		if err != nil {
			t.Fatal(err)
		}
		_, mac := c.Apps["mac"]
		if mac != (platform == "darwin") {
			t.Fatalf("incorrect apps for %s: %+v", platform, c.Apps)
		}
		base := filepath.Join(home, ".config")
		rename := ".myrc"
		if platform == "windows" {
			base = filepath.Join(home, "AppData", "Local")
			rename = "_myrc"
		}
		if c.Apps["editor"].Target != filepath.Join(base, "nvim") || c.Apps["console"].Rename != rename {
			t.Fatalf("%s: %+v", platform, c.Apps)
		}
	}
	custom := filepath.Join(home, "redirected")
	t.Setenv("LOCALAPPDATA", custom)
	if got, err := expand("${NVIM_CONFIG}", home, "windows"); err != nil || got != filepath.Join(custom, "nvim") {
		t.Fatalf("redirected: %q, %v", got, err)
	}
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "xdg"))
	t.Setenv("NVIM_APPNAME", "nvim-dev")
	for _, platform := range []string{"windows", "linux", "darwin"} {
		if got, err := expand("${NVIM_CONFIG}", home, platform); err != nil || got != filepath.Join(home, "xdg", "nvim-dev") {
			t.Fatalf("%s: %q, %v", platform, got, err)
		}
	}
	t.Setenv("NVIM_APPNAME", "../escape")
	if _, err := expand("${NVIM_CONFIG}", home, "windows"); err == nil {
		t.Fatal("unsafe NVIM_APPNAME accepted")
	}
}

func TestRejectInvalidConfiguration(t *testing.T) {
	home := t.TempDir()
	t.Setenv("TEST_UNSET", "")
	for _, v := range []string{
		"apps: {}",
		"apps: {}\n---\napps: {}",
		"apps: {bad: {src: demo, target: ~/x}}",
		"apps: {bad: {source: demo, target: ~/x, chek: nvim}}",
		"apps: {bad: {source: demo, target: ~/x, windows: {targt: ~/foo}}}",
		"apps: {bad: {source: demo, target: ~/x, platforms: [osx]}}",
		"apps: {bad: {source: ../demo, target: ~/x}}",
		"apps: {bad: {source: demo, target: relative}}",
		"apps: {bad: {source: demo, target: ~/../x}}",
		"apps: {bad: {source: demo, target: '${TEST_UNSET}/cfg'}}",
		"apps: {bad: {source: demo, target: ~/x, include: []}}",
		"apps: {bad: {source: demo, target: ~/x, include: ['../bad']}}",
		"apps: {bad: {source: demo, target: ~/x, include: ['**/*.lua']}}",
		"apps: {bad: {source: demo, target: ~/x, include: ['[']}}",
		"apps: {bad: {source: demo, target: ~/x, check: run}}",
		"apps: {bad: {source: demo, target: ~/x, check: nvim}}",
	} {
		if _, err := decode(strings.NewReader(v), home, home, runtime.GOOS); err == nil {
			t.Errorf("accepted %s", v)
		}
	}
}
