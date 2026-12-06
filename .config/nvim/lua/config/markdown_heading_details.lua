-- Extra decorations alongside render-markdown's inline heading blocks.
local M = { extends = true }
local heading_query

local function apply_highlights()
  local backgrounds = { "#24435c", "#382f50", "#203e36", "#413822", "#432e30", "#153842" }
  local foregrounds = { "Title", "Keyword", "DiagnosticOk", "DiagnosticWarn", "Number", "DiagnosticInfo" }
  for level, background in ipairs(backgrounds) do
    vim.api.nvim_set_hl(0, "RenderMarkdownH" .. level, { link = foregrounds[level] })
    local style = { bg = background }
    if level == 1 then
      style.underline = true
      style.overline = true
      style.sp = "#6589a3"
    end
    vim.api.nvim_set_hl(0, "RenderMarkdownH" .. level .. "Bg", style)
  end
end

function M.setup()
  apply_highlights()
  vim.api.nvim_create_autocmd("ColorScheme", {
    group = vim.api.nvim_create_augroup("MarkdownHeadings", { clear = true }),
    callback = apply_highlights,
  })
end

function M.parse(ctx)
  heading_query = heading_query or vim.treesitter.query.parse("markdown", [[
    (atx_heading . (_) @marker)
    (setext_heading [(setext_h1_underline) (setext_h2_underline)] @marker)
  ]])

  local marks, counters = {}, {}
  for _, marker in heading_query:iter_captures(ctx.root, ctx.buf) do
    local level = tonumber(marker:type():match("_h(%d)_"))
    local heading = marker:parent()
    local row, col = heading:start()
    for i = #counters, level + 1, -1 do counters[i] = nil end
    for i = #counters + 1, level - 1 do counters[i] = 0 end
    counters[level] = (counters[level] or 0) + 1

    local group = "RenderMarkdownH" .. level
    -- VS Code's virtual grid extends past the visible right edge.
    local label = "§ " .. table.concat(counters, ".")
    if vim.g.vscode then
      col = #vim.api.nvim_buf_get_lines(ctx.buf, row, row + 1, false)[1]
      label = "  " .. label
    end
    marks[#marks + 1] = {
      start_row = row, start_col = col, conceal = "head_icon",
      opts = {
        virt_text = { { label, { group, group .. "Bg" } } },
        virt_text_pos = vim.g.vscode and "inline" or "eol_right_align",
        priority = 1000,
      },
    }
  end
  return marks
end

return M
