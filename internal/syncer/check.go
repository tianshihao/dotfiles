package syncer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Check an isolated copy of the candidate configuration. Reuse the installed
// plugin tree but do not let lazy.nvim bootstrap, update or install plugins.
const preflight = `
local data = vim.fn.stdpath("data") .. "/lazy/lazy.nvim"
if vim.fn.isdirectory(data) ~= 1 then
  print("lazy.nvim is missing. Apply the config and start nvim normally to install it.")
  vim.cmd("cquit 1")
end
vim.opt.rtp:prepend(data)
local lazy = require("lazy")
local setup = lazy.setup
lazy.setup = function(opts)
  opts.install = opts.install or {}
  opts.install.missing = false
  opts.checker = {enabled=false}
  opts.change_detection = {enabled=false}
  opts.readme = {enabled=false}
  opts.pkg = {enabled=false}
  return setup(opts)
end
`
const startupTest = `
if vim.v.errmsg ~= "" then print(vim.v.errmsg); vim.cmd("cquit 1") end
if vim.env.DOTCTL_LAZY == "1" then
 for name,plugin in pairs(require("lazy.core.config").plugins) do
  if not plugin._.installed and plugin._.cond ~= false then
   print("Missing plugin: " .. name .. ". Apply the config and start nvim normally, then retry this check.")
   vim.cmd("cquit 1")
  end
 end
end
print("dotctl-startup-ok")
vim.cmd("qa!")
`

func (e Engine) validateFiles(files map[string][]byte) error {
	if len(files) == 0 {
		return errors.New("empty candidate")
	}
	if e.Rule.Check != "nvim" {
		return nil
	}
	if files["init.lua"] == nil {
		return errors.New("nvim: missing init.lua")
	}
	if data, ok := files["lazy-lock.json"]; ok && !json.Valid(data) {
		return errors.New("invalid lazy-lock.json")
	}
	return nil
}

func checkNvim(files map[string][]byte) error {
	root, err := os.MkdirTemp("", "dotctl-check-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(root)
	app := filepath.Join(root, "nvim")
	for k, b := range files {
		name := filepath.Join(app, filepath.FromSlash(k))
		if err = os.MkdirAll(filepath.Dir(name), 0700); err != nil {
			return err
		}
		if err = os.WriteFile(name, b, 0600); err != nil {
			return err
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	args := []string{"--headless", "-n", "-i", "NONE", "-u", filepath.Join(app, "init.lua")}
	lazy := files["lua/config/lazy.lua"] != nil
	if lazy {
		args = append(args, "--cmd", "lua "+preflight)
	}
	args = append(args, "-c", "lua "+startupTest)
	cmd := exec.CommandContext(ctx, "nvim", args...)
	cmd.Dir = app
	cmd.Env = append(os.Environ(), "XDG_CONFIG_HOME="+root, "XDG_STATE_HOME="+filepath.Join(root, "state"), "XDG_CACHE_HOME="+filepath.Join(root, "cache"), "NVIM_LOG_FILE="+filepath.Join(root, "log"), "DOTCTL_LAZY=0", "NVIM_APPNAME=nvim")
	if lazy {
		cmd.Env = append(cmd.Env, "DOTCTL_LAZY=1")
	}
	if runtime.GOOS == "windows" && strings.Contains(strings.ToLower(os.Getenv("LOCALAPPDATA")), "#!sandbox") {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		cmd.Env = append(cmd.Env, "LOCALAPPDATA="+filepath.Join(home, "AppData", "Local"))
	}
	b, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return fmt.Errorf("nvim check: %w", ctx.Err())
	}
	if err != nil || !strings.Contains(string(b), "dotctl-startup-ok") {
		return fmt.Errorf("nvim check failed (%v): %s", err, strings.TrimSpace(string(b)))
	}
	return nil
}
