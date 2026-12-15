-- Run with the installed config: nvim --headless -n -i NONE -c "luafile tests/markdown_vscode.lua"
-- Capture the VS Code API payload after the actual render-markdown parse.
local api = vim.api
local function check()
  local payload, clears = nil, 0
  vim.g.vscode = 1
  package.loaded.vscode = { eval_async = function(_, opts)
    payload = opts.args
    if not payload.groups then clears = clears + 1 end
  end }
  local buf = api.nvim_get_current_buf()
  vim.b.vscode_uri = "file:///markdown-test.md"
  local lines = {
    "中😀**绿** and __bold__", [[\*literal\* and `**inline**`]], "",
    "## 标题 " .. ("Long text "):rep(16) .. "尾", "", "- [x] done", "", "> [!NOTE]", "> sample", "",
    "```markdown", "**raw**", "```", "", "- [-] task", "",
    "# 2026-12-13 Sun", "", "Setext", "======", "",
    "> Quote", "continued", ">", "> > nested", "",
    "> ## Inside", "> ```lua", "> local n = 1", "> ```", "",
    "---", "", "- > Quote", "  continued", "  ", "  Next paragraph", "",
    "```markdown", "> literal", "```", "",
  }
  for _ = 1, 200 do table.insert(lines, "") end
  table.insert(lines, "**end**")
  api.nvim_buf_set_lines(buf, 0, -1, false, lines)
  vim.bo.filetype = "markdown"
  local state = require("render-markdown.state")
  assert(#state.validate() == 0, vim.inspect(state.validate()))
  assert(vim.wait(1500, function() return payload and payload.groups end), "No decoration update")
  assert(payload.uri == vim.b.vscode_uri)

  local function hidden(r, col)
    for _, range in ipairs(payload.hidden) do
      if range[1] == r and range[2] <= col and range[3] > col then return true end
    end
    return false
  end
  for _, col in ipairs({3, 4, 6, 7, 13, 14, 19, 20}) do
    assert(hidden(0, col), "Expected hidden marker at UTF-16 column " .. col)
  end
  assert(not hidden(0, 5) and not hidden(1, 1) and not hidden(1, 17) and not hidden(11, 0))
  assert(not hidden(14, 6), "Checkbox padding hid the first character of the task")
  local bold
  for _, group in ipairs(payload.groups) do
    if group.style.fontWeight == "bold" and group.style.color == "#c5e478" then bold = group end
  end
  assert(bold and vim.deep_equal(bold.ranges[1], { 0, 3, 0, 8 }), vim.inspect(bold))
  local labels = vim.tbl_map(function(item) return item[3].contentText end, payload.inserts)
  for _, text in ipairs({ "▌▌", "Note", state.get(buf).checkbox.checked.icon:match("^%S+") }) do
    assert(table.concat(labels):find(text, 1, true), "Missing " .. text)
  end
  assert(not table.concat(labels):find("§"), "Section number shifts the heading text")
  assert(#payload.labels == 4 and payload.labels[1][1] == 3)
  assert(payload.labels[1][2].contentText == "§ 0.1")
  local function assert_transparent(style)
    assert(not style.textDecoration and not style.backgroundColor, vim.inspect(style))
  end
  for _, item in ipairs(payload.inserts) do
    if item[1] == 16 or item[1] == 18 or item[1] == 10 or item[1] == 27 then
      assert_transparent(item[3])
    end
    assert(item[1] ~= 19, "Extra icon on Setext marker line")
  end
  for _, item in ipairs(payload.labels) do
    if item[1] == 16 or item[1] == 18 then assert_transparent(item[2]) end
  end
  local bands, code_rows, quote_rows, rules = {}, {}, {}, {}
  local function rows(group, result)
    assert(group.style.isWholeLine, vim.inspect(group))
    for _, range in ipairs(group.ranges) do result[#result + 1] = range[1] end
  end
  for _, group in ipairs(payload.groups) do
    if group.style.backgroundColor == "#24435c" then
      assert(group.style.borderStyle == "solid" and group.style.borderWidth == "0 0 2px 0")
      assert(group.style.borderColor == "#6589a3" and not group.style.textDecoration)
      rows(group, bands)
    elseif group.style.backgroundColor == "#382f50" then
      assert(group.style.isWholeLine and not group.style.borderWidth, "Missing H2 band or unexpected rule")
    elseif group.style.backgroundColor == "#102b3e" then
      rows(group, code_rows)
    elseif group.style.backgroundColor == "#16252f" then
      assert(not group.style.color and not group.style.fontStyle)
      rows(group, quote_rows)
    elseif group.style.borderWidth == "0 0 1px 0" then
      rows(group, rules)
    end
  end
  assert(vim.deep_equal(bands, { 16, 18 }), vim.inspect(bands))
  assert(vim.deep_equal(code_rows, { 10, 11, 12, 27, 28, 29, 38, 39, 40 }), vim.inspect(code_rows))
  assert(vim.deep_equal(quote_rows, { 7, 8, 21, 22, 23, 24, 33, 34 }), vim.inspect(quote_rows))
  assert(vim.deep_equal(rules, { 31 }), vim.inspect(rules))

  local render = require("render-markdown")
  local initial_clears = clears
  for _, text in ipairs({ "a", "ab", "abc", "" }) do
    local current = payload
    api.nvim_buf_set_lines(buf, 4, 5, false, { text })
    render.render({ buf = buf })
    assert(vim.wait(1000, function() return payload ~= current and payload.groups end, 5))
    assert(clears == initial_clears, "Cleared the document during an edit")
  end
  render.buf_disable()
  assert(vim.wait(1000, function() return not payload.groups end), "Stale decorations after disable")
  assert(clears == initial_clears + 1)
  render.buf_enable()
  assert(vim.wait(1000, function() return payload.groups end), "Did not re-render")
  vim.g.markdown_h1_overline = true
  render.render({ buf = buf })
  assert(vim.wait(1000, function()
    for _, group in ipairs(payload.groups or {}) do
      if group.style.isWholeLine and group.style.borderWidth == "2px 0" then return true end
    end
    return false
  end), "Missing optional VS Code top border")
  require("config.markdown_vscode").scroll(buf, #lines - 8, #lines - 1)
  assert(vim.wait(1000, function() return hidden(#lines - 1, 0) end), "Offscreen bold not updated")
  assert(#payload.labels == 0, "Offscreen labels kept")
  assert(vim.deep_equal(lines, api.nvim_buf_get_lines(buf, 0, -1, false)), "Markdown source changed")
end

local ok, err = xpcall(check, debug.traceback)
if not ok then api.nvim_err_writeln(err); vim.cmd("cquit") end
print("PASS VS Code Markdown decorations")
vim.cmd("qa!")
