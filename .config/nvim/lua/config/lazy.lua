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
local is_windows = vim.fn.has("win32") == 1

-- Older checkouts need a native Windows build. WSL bash would build a Linux .so.
local function build_windows_icu(plugin)
  local function has_dll()
    return vim.fn.filereadable(plugin.dir .. "/lib/cjk_icu.dll") == 1
      or vim.fn.filereadable(plugin.dir .. "/native/cjk_icu.dll") == 1
  end
  if has_dll() then return end
  local bash = vim.fn.exepath("bash")
  for _, root in ipairs({ vim.env.MSYS2_ROOT or "", vim.fn.expand("~/scoop/apps/msys2/current"), "C:/msys64" }) do
    if root ~= "" and vim.fn.executable(root .. "/usr/bin/bash.exe") == 1 then
      bash = root .. "/usr/bin/bash.exe"
      break
    end
  end
  if bash == "" or bash:lower():match("windowsapps") or bash:lower():match("system32") then
    error("cjk-motion: install MSYS2 UCRT64 or use a checkout with cjk_icu.dll")
  end
  local result = vim.system({ bash, "-lc", "bash tools/build_icu.sh" }, {
    cwd = plugin.dir, env = { MSYSTEM = "UCRT64", CHERE_INVOKING = "1" },
  }):wait()
  if result.code ~= 0 or not has_dll() then
    error("cjk-motion: Windows ICU build failed: " .. (result.stderr or ""))
  end
end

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
      build = is_windows and build_windows_icu or "bash tools/build_icu.sh",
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
        -- Night Owl only resets 'background' and g:colors_name in setup().
        vim.api.nvim_create_autocmd("ColorSchemePre", {
          pattern = "night-owl",
          callback = function() require("night-owl").setup() end,
        })
        vim.cmd.colorscheme("night-owl")
      end,
    },
    { "aonemd/quietlight.vim", lazy = true },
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
        local telekasten = require("telekasten")
        local execute = os.execute
        if is_windows then
          os.execute = function(cmd)
            return execute((cmd:gsub("/dev/null", "NUL")))
          end
        end
        local ok, err = pcall(telekasten.setup, {
          home = vim.fn.expand("~/vault"),
        })
        os.execute = execute
        if not ok then error(err) end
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
        local opts = {
          set_default_events      = { "InsertLeave", "FocusGained" },
          set_previous_events     = { "InsertEnter" },
          keep_quiet_on_no_binary = true,
          async_switch_im         = true,
          async_switch_im_wait    = 100, -- 增加延迟，单位毫秒
        }
        -- Keep the plugin's matching command and keyboard ID for WSL, IBus and Fcitx.
        if is_windows then
          local exe = vim.fn.expand("~/im-select.exe")
          if vim.fn.executable(exe) == 1 then opts.default_command = exe end
        elseif vim.fn.has("macunix") == 1 and vim.fn.executable("im-select") == 1 then
          opts.default_command = "im-select"
        end
        require("im_select").setup(opts)
      end,
    },
    {
      "tianshihao/render-markdown.nvim",
      name = "render-markdown-dotfiles.nvim",
      branch = "dotfiles",
      commit = "9e7ec25e0ce9dbecb5d2d36c9f44343800c84518",
      -- Set the fence injection query before Tree-sitter creates a parser.
      lazy = false,
      dependencies = { "nvim-tree/nvim-web-devicons" },
      init = function() vim.treesitter.language.register("markdown", "telekasten") end,
      opts = function() return require("render-markdown.dotfiles").options() end,
      config = function(plugin, opts)
        if vim.g.vscode and vim.fn.executable("git") == 1 then
          -- Lazy installs missing plugins at startup but leaves existing checkouts alone.
          -- Check the Git revision, not the lockfile that dotctl just synchronized.
          vim.system({ "git", "rev-parse", "HEAD" }, { cwd = plugin.dir, text = true }, function(result)
            if result.code ~= 0 or vim.trim(result.stdout) == plugin.commit then return end
            vim.schedule(function()
              vim.notify(("Markdown renderer is at %s; dotfiles expects %s. Run :Lazy update %s, then reload VS Code.")
                :format(vim.trim(result.stdout):sub(1, 7), plugin.commit:sub(1, 7), plugin.name), vim.log.levels.WARN)
            end)
          end)
        end
        require("render-markdown.dotfiles").setup()
        require("render-markdown").setup(opts)
      end,
    },
  },
  install = { colorscheme = { disabled["night-owl.nvim"] and "default" or "night-owl" } },
  checker = { enabled = false },
})
