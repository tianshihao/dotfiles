-- With this config active, run from .config/nvim:
-- nvim --headless -n -i NONE -c "luafile tests/markdown.lua"
local api = vim.api

local function row(n)
  local cells = {}
  for col = 1, vim.o.columns do cells[col] = vim.fn.screenstring(n, col) end
  return table.concat(cells)
end

local function style(word, expected)
  local line = row(1)
  local start = assert(line:find(word, 1, true), line)
  local col = vim.fn.strdisplaywidth(line:sub(1, start - 1))
  local attr = api.nvim__inspect_cell(1, 0, col)[2]
  for key, value in pairs(expected) do
    assert(attr[key] == value, word .. " " .. key .. ": " .. vim.inspect(attr))
  end
end

local function check()
  vim.cmd("set columns=100 lines=32 nowrap nonumber norelativenumber")
  api.nvim__inspect_cell(1, 0, 0) -- Enable highlight inspection before the first redraw.
  local lines = {
    "**粗体** __bold__ *italic* ***both*** ~~strike~~ ==mark==", "",
    "# Heading", "", "[docs](https://example.org)", "", "> Quote", "",
    "- [ ] todo", "- [x] done", "", "| Key | Value |", "| --- | --- |", "| row | **cell** |", "",
    [[\*literal\* and `**inline**`]], "", "```lua", "-- **fenced**", "```", "",
    "```markdown", "**raw** and `code`", "```",
  }
  api.nvim_buf_set_lines(0, 0, -1, false, lines)
  api.nvim_win_set_cursor(0, { 1, 0 })
  vim.bo.filetype = "markdown"
  local state = require("render-markdown.state")
  local errors = state.validate()
  assert(#errors == 0, vim.inspect(errors))
  assert(vim.wait(2000, function()
    vim.cmd("redraw!")
    return row(3):find("§ 1") ~= nil
  end), "Heading rendering timed out")

  assert(vim.trim(row(1)) == "粗体 bold italic both strike mark", row(1))
  local green = { foreground = 0xc5e478, bold = true }
  style("粗体", green)
  style("bold", green)
  style("both", { foreground = 0xc5e478, bold = true, italic = true })
  style("italic", { foreground = 0xc792ea, italic = true })
  style("strike", { strikethrough = true })
  local screen = table.concat(vim.tbl_map(row, vim.fn.range(1, 24)), "\n")
  local boxes = state.get(api.nvim_get_current_buf()).checkbox
  for _, text in ipairs({ "▌ Heading", "▋ Quote", boxes.checked.icon, boxes.unchecked.icon,
    "│ row │ cell", [[\*literal\* and **inline**]], "-- **fenced**", "**raw** and `code`", "docs" }) do
    assert(screen:find(text, 1, true), "Missing " .. text .. "\n" .. screen)
  end
  assert(not screen:find("https://", 1, true), "Link destination still visible")
  local function cell(line, word)
    local text = row(line)
    local pos = assert(text:find(word, 1, true), text)
    return vim.fn.strdisplaywidth(text:sub(1, pos - 1))
  end
  local function background(line, col)
    return api.nvim__inspect_cell(1, line - 1, col)[2].background
  end
  local function check_boxes()
    for i, kind in ipairs({ "unchecked", "checked" }) do
      local line = i + 8
      local column = cell(line, boxes[kind].icon)
      local body = cell(line, i == 1 and "todo" or "done")
      for offset = column, body - 1 do
        assert(background(line, offset) == background(line, body), kind .. " background")
      end
    end
  end
  check_boxes()
  assert(row(3):match("§ 1$"), row(3))
  local icons = state.get(api.nvim_get_current_buf()).heading.icons
  assert(icons({ level = 1 }) == "▌ ")
  local original = vim.g.GuiLoaded
  vim.g.GuiLoaded = 1
  local qt_icon = icons({ level = 1 })
  assert(qt_icon == "▌ " and vim.fn.strdisplaywidth(qt_icon) == 2)
  assert(icons({ level = 2 }) == "▌▌ ")
  vim.g.GuiLoaded = original
  local function h1_edge(line, top)
    -- Check the title, trailing background and the right-aligned section label.
    for _, col in ipairs({ 2, 75, vim.o.columns - 1 }) do
      local attr = api.nvim__inspect_cell(1, line - 1, col)[2]
      assert(attr.background == 0x24435c and attr.special == 0x6589a3, "H1 colors lost")
      assert(attr.underline and (attr.overline or false) == top, "H1 rule missing or misplaced")
    end
  end
  h1_edge(3, false)
  assert(not api.nvim__inspect_cell(1, 2, 0)[2].underline, "H1 icon underlined")
  assert(vim.trim(row(4)) == "" and row(5):find("docs"), "H1 consumed a blank line")
  for _, token in ipairs({ "lua", "-- **fenced**", "markdown", "**raw**" }) do
    local line = assert(vim.iter(vim.fn.range(1, 28)):find(function(n)
      return row(n):find(token, 1, true)
    end))
    assert(background(line, 75) == 0x102b3e, token .. " code background")
    assert(vim.fn.screenstring(line, 76) == " ", token .. " uses block glyphs")
    if token == "lua" or token == "markdown" then
      assert(background(line + 2, 75) == 0x102b3e)
      assert(vim.fn.screenstring(line + 2, 76) == " ", "Bottom fence uses block glyphs")
    end
  end
  assert(vim.deep_equal(lines, api.nvim_buf_get_lines(0, 0, -1, false)), "Markdown source changed")

  vim.cmd.colorscheme("night-owl")
  vim.bo.filetype = "telekasten"
  vim.cmd("redraw!")
  style("粗体", green)
  check_boxes()

  -- Adjacent headings, Setext and EOF must not lose their following content.
  vim.bo.filetype = "markdown"
  -- Exercise two immediate renders without the normal typing throttle.
  state.get(api.nvim_get_current_buf()).debounce = 0
  vim.wo.wrap = true
  local sample = { "Before", "", "# First", "## Second", "", "Setext", "=====", "Body", "",
    "# " .. ("long "):rep(24) .. "End", "", "# Another", "# Last" }
  api.nvim_buf_set_lines(0, 0, -1, false, sample)
  local function render()
    require("render-markdown").render({ buf = api.nvim_get_current_buf() })
    assert(vim.wait(1500, function()
      vim.cmd("redraw!")
      return row(3):match("§ 1$") and row(3):find("First") and row(4):find("Second")
    end, 10), "Missing adjacent headings")
  end
  render()
  assert(row(4):match("§ 1%.1$") and not api.nvim__inspect_cell(1, 3, 75)[2].underline)
  assert(row(6):match("§ 2$") and row(7):find("Body"))
  assert(row(10):find("End") and row(10):match("§ 3$"), row(10))
  assert(row(12):match("§ 4$") and row(13):match("§ 5$"))
  for _, line in ipairs({ 3, 6, 10, 12, 13 }) do h1_edge(line, false) end
  assert(api.nvim_win_text_height(0, {}).fill == 0, "H1 added a virtual line")
  vim.g.markdown_h1_overline = true
  require("render-markdown").render({ buf = api.nvim_get_current_buf() })
  assert(vim.wait(1500, function()
    vim.cmd("redraw!")
    return api.nvim__inspect_cell(1, 2, 75)[2].overline
  end, 10), "Optional top edge missing")
  h1_edge(3, true)
  assert(api.nvim_win_text_height(0, {}).fill == 0, "H1 overline added a virtual line")
  assert(vim.deep_equal(sample, api.nvim_buf_get_lines(0, 0, -1, false)))
end

local ok, err = xpcall(check, debug.traceback)
if not ok then api.nvim_err_writeln(err); vim.cmd("cquit") end
print("PASS Markdown rendering")
vim.cmd("qa!")
