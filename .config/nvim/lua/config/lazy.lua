local lazypath = vim.fn.stdpath("data") .. "/lazy/lazy.nvim"
if not (vim.uv or vim.loop).fs_stat(lazypath) then
  local lazyrepo = "https://github.com/folke/lazy.nvim.git"
  local out = vim.fn.system({ "git", "clone", "--filter=blob:none", "--branch=stable", lazyrepo, lazypath })
  if vim.v.shell_error ~= 0 then
    error("Failed to clone lazy.nvim: " .. out)
  end
end
vim.opt.rtp:prepend(lazypath)

local cjk_dir = vim.fn.expand("~/source/repos/cjk-motion.nvim")
local disabled = vim.g.vscode and require("config.vscode_disabled") or {}
require("lazy").setup({
  defaults = {
    cond = function(plugin) return not disabled[plugin.name] end,
  },
  spec = {
    require("config.motions"),
    require("config.editing"),
    require("config.multicursor"),
    require("config.objects"),
    {
      "tianshihao/cjk-motion.nvim",
      dir = vim.fn.isdirectory(cjk_dir) == 1 and cjk_dir or nil,
      build = "bash tools/build_icu.sh",
      config = function(_, opts)
        require("cjk-motion").setup(opts)
        if #vim.api.nvim_get_runtime_file("lua/cjk-motion/camel.lua", false) > 0 then
          require("cjk-motion.camel").setup()
        end
      end,
      lazy = false,
      opts = {
        provider = "zh",
        pinyin = "mspy",
        find_keys = { t = "<M-t>", T = "<M-T>" },
      },
    },
    {
      "nvim-tree/nvim-web-devicons",
      lazy = true,
    },
    {
      "echasnovski/mini.icons",
      lazy = true,
    },
    {
      "folke/which-key.nvim",
      opts = {},
    },
    {
      "oxfist/night-owl.nvim",
      lazy = false,
      priority = 1000,
      config = function()
        require("night-owl").setup()
        vim.cmd.colorscheme("night-owl")
      end,
    },
    {
      "nvim-telescope/telescope.nvim",
      dependencies = { "nvim-lua/plenary.nvim" },
      config = function()
        require("telescope").setup {}
      end,
    },
    {
      "renerocksai/telekasten.nvim",
      dependencies = { "nvim-telescope/telescope.nvim", "folke/which-key.nvim" },
      config = function()
        -- telekasten probes ripgrep with a POSIX redirect (`> /dev/null`), which
        -- cmd.exe rejects with a path-not-found error; map it to NUL on Windows.
        local execute = os.execute
        if vim.fn.has("win32") == 1 then
          os.execute = function(cmd)
            return execute((cmd:gsub("/dev/null", "NUL")))
          end
        end
        require('telekasten').setup({
          home = vim.fn.expand("~/vault"),
        })
        os.execute = execute
        require("which-key").add({
          { "<leader>t", group = "Telekasten" },
          { "<leader>tf", '<cmd>lua require("telekasten").search_notes()<CR>', desc = "Search in notes" },
          { "<leader>tp", '<cmd>lua require("telekasten").panel()<CR>', desc = "Panel/Palette" },
          { "<leader>tt", '<cmd>lua require("telekasten").goto_today()<CR>', desc = "Goto today" },
          { "<leader>tn", '<cmd>lua require("telekasten").find_daily_notes()<CR>', desc = "Find daily notes" },
          { "<leader>tg", '<cmd>lua require("telekasten").show_tags()<CR>', desc = "Show tags panel" },
        })
      end,
    },
    {
      "keaising/im-select.nvim",
      config = function()
        local is_windows = vim.fn.has("win32") == 1
        local is_mac = vim.fn.has("macunix") == 1
        local opts = {
          set_default_events      = { "InsertLeave", "FocusGained" },
          set_previous_events     = { "InsertEnter" },
          keep_quiet_on_no_binary = false,
          async_switch_im         = true,
          async_switch_im_wait    = 100, -- 增加延迟，单位毫秒
        }
        if is_windows then
          -- Windows 英文键盘 = 1033，im-select 未加入 PATH 时用 ~/im-select.exe
          local exe = vim.fn.expand("~/im-select.exe")
          opts.default_im_select = "1033"
          opts.default_command = vim.fn.executable(exe) == 1 and exe or "im-select"
        elseif is_mac then
          opts.default_im_select = "com.apple.keylayout.ABC"
          opts.default_command = "im-select"
        else
          opts.default_im_select = "xkb:us::eng" -- ibus
        end
        require("im_select").setup(opts)
      end,
    },
    {
      "MeanderingProgrammer/render-markdown.nvim",
      ft = { "markdown", "telekasten" },
      dependencies = { "nvim-tree/nvim-web-devicons" },
      init = function()
        vim.treesitter.language.register("markdown", "telekasten")
        require("config.markdown_heading_details").setup()
      end,
      opts = {
        render_modes = { "n", "c", "t", "i" },
        anti_conceal = { ignore = { head_background = true } },
        checkbox = vim.g.vscode and {
          checked = { icon = "☑  ", scope_highlight = "RenderMarkdownChecked" },
          unchecked = { icon = "☐  " },
        } or nil,
        heading = {
          icons = { "▌ ", "▌▌ ", "▌▌▌ ", "▌▌▌▌ ", "▌▌▌▌▌ ", "▌▌▌▌▌▌ " },
          position = "inline",
          sign = false,
          width = "full",
          left_pad = { 0, 2, 4, 6, 8, 10 },
        },
        custom_handlers = { markdown = require("config.markdown_heading_details") },
      },
    },
  },
  install = { colorscheme = { disabled["night-owl.nvim"] and "default" or "night-owl" } },
  checker = { enabled = false },
})
