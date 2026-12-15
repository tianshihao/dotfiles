-- nvim --headless -u NONE -i NONE -l tests/markdown_theme.lua
-- Separate processes and isolated state so testing cannot change a user's theme.
local jobs, state = {}, vim.fn.tempname()
local function start(vscode)
  local args = { vim.v.progpath, "--headless", "--embed", "-n", "-i", "NONE" }
  if vscode then
    vim.list_extend(args, { "--cmd", [[lua vim.g.vscode=1; package.loaded.vscode={eval_async=function(_,o) _G.doc=o.args end}]] })
  end
  local id = vim.fn.jobstart(args, { rpc = true, env = { XDG_STATE_HOME = state },
    on_stderr = function(_, data) print(table.concat(data, "\n")) end })
  assert(id > 0)
  table.insert(jobs, id)
  return function(code, ...)
    return vim.rpcrequest(id, "nvim_exec_lua", code, { ... })
  end
end

local function check()
  local editor = start(true)
  editor([[
    vim.b.vscode_uri = "file:///theme-test.md"
    vim.api.nvim_buf_set_lines(0,0,-1,false,{"**粗体** *italic*", "", "# Heading", "", "~~strike~~", "", "> Quote"})
    vim.bo.filetype = "markdown"
  ]])
  local native = start(false)
  native([[
    -- A headless test has no terminal. Simulate the interactive UI check only.
    vim.api.nvim_list_uis = function() return { { rgb = true } } end
    vim.api.nvim_buf_set_lines(0,0,-1,false,{"**粗体** *italic*", "", "# Heading"})
    vim.bo.filetype = "markdown"
  ]])
  local initial = native("return require('config.markdown_theme').current")
  assert(initial.strong == 0xc5e478)
  for _, name in ipairs({ "quietlight", "habamax", "night-owl" }) do
    local palette = native([[
      vim.cmd.colorscheme(...)
      assert(vim.g.colors_name == (...))
      local p = require("config.markdown_theme").current
      assert(vim.api.nvim_get_hl(0,{name="@markup.strong.markdown_inline",link=false}).fg == p.strong)
      return p
    ]], name)
    if name == "quietlight" then assert(palette.bg == 0xf5f5f5 and palette.strong == 0x448c27) end
    if name == "night-owl" then assert(vim.deep_equal(initial, palette)) end
    local function matches()
      return editor([[
        local p = ...
        if not _G.doc or not doc.groups then return false end
        local theme = require("config.markdown_theme")
        if not vim.deep_equal(p, theme.current) then return false end
        local strong, quote = false, false
        for _, group in ipairs(doc.groups) do
          if group.style.fontWeight == "bold" and group.style.color == ("#%06x"):format(p.strong) then
            strong = true
          end
          if group.style.isWholeLine and group.ranges[1][1] == 6 then
            quote = group.style.backgroundColor == ("#%06x"):format(theme.quote_background(p))
          end
        end
        return strong and quote and (not doc.base or doc.base.backgroundColor == ("#%06x"):format(p.bg))
      ]], palette)
    end
    assert(vim.wait(4000, matches, 100), "Palette did not reach open Markdown buffer: " .. name)
    print(("PASS %s #%06x on #%06x"):format(name, palette.strong, palette.bg))
  end
end

local ok, err = xpcall(check, debug.traceback)
for _, id in ipairs(jobs) do pcall(vim.rpcnotify, id, "nvim_command", "qa!") end
vim.fn.jobwait(jobs, 3000)
if not ok then error(err) end
