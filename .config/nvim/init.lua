-- ============================================================================
-- Basic Editor Settings
-- ============================================================================
vim.opt.secure = true
vim.opt.number = true
vim.opt.relativenumber = true
vim.opt.cursorline = true
vim.opt.tabstop = 2
vim.opt.shiftwidth = 2
vim.opt.softtabstop = 2
-- vim.opt.termencoding = "utf-8"
vim.opt.fileencodings = { "utf-8" }
vim.opt.compatible = false
vim.opt.incsearch = true
vim.opt.hlsearch = true


-- ============================================================================
-- Font settings (only for GUI clients)
-- ============================================================================
local fallback = vim.fn.has("win32") == 1 and "Consolas"
  or vim.fn.has("macunix") == 1 and "Menlo" or "monospace"
vim.g.gui_font_size = 20
local size = ":h" .. vim.g.gui_font_size
if vim.g.neovide then
  -- Neovide expects a single size after the entire fallback list.
  vim.o.guifont = "Sarasa Term SC,Sarasa Term SC Nerd," .. fallback .. size
else
  vim.opt.guifont = { "Sarasa Term SC" .. size, fallback .. size }
end


-- ============================================================================
-- Neovide specific settings
-- ============================================================================
if vim.g.neovide then
  vim.g.neovide_font_hinting = "none"
  vim.g.neovide_font_edging = "antialias"
end


-- ============================================================================
-- Keymap settings
-- ============================================================================
vim.g.mapleader = " "


vim.opt.matchpairs:append("<:>")
vim.opt.clipboard = vim.fn.has("win32") == 1 and "unnamed" or "unnamedplus"

require("config.lazy")
require("config.keymaps")
require("config.autocmds")
