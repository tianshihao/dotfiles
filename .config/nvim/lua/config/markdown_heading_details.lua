-- Extra decorations alongside render-markdown's inline heading blocks.
local M = { extends = true }
local heading_query

-- Use the heading's own cells. A separate highlight leaves the inline
-- marker intact and keeps the rule independent of neighboring lines.
local function edge(marks, row, col, group)
  marks[#marks + 1] = {
    start_row = row, start_col = col, conceal = "head_background",
    opts = { end_row = row + 1, hl_group = group, hl_eol = true },
  }
end

function M.parse(ctx)
  heading_query = heading_query or vim.treesitter.query.parse("markdown", [[
    (atx_heading . (_) @marker)
    (setext_heading [(setext_h1_underline) (setext_h2_underline)] @marker)
  ]])

  local marks, counters = {}, {}
  local native = not vim.g.vscode and require("render-markdown.request.context").get(ctx.buf)
  for _, marker in heading_query:iter_captures(ctx.root, ctx.buf) do
    local level = tonumber(marker:type():match("_h(%d)_"))
    local heading = marker:parent()
    local row, col = heading:start()
    for i = #counters, level + 1, -1 do counters[i] = nil end
    for i = #counters + 1, level - 1 do counters[i] = 0 end
    counters[level] = (counters[level] or 0) + 1

    local group = "RenderMarkdownH" .. level
    if level == 1 and native and native.config.heading.enabled and native.view:overlaps(heading) then
      local setext = marker:type() == "setext_h1_underline"
      if native.config.heading[setext and "setext" or "atx"] then
        -- Setext's marker is hidden. Style the last visible text row.
        local last = setext and marker:start() - 1 or row
        edge(marks, last, col, "RenderMarkdownH1Border")
        if vim.g.markdown_h1_overline then edge(marks, row, col, "RenderMarkdownH1Top") end
      end
    end
    marks[#marks + 1] = {
      start_row = row, start_col = col, conceal = "head_icon",
      opts = {
        virt_text = { { "§ " .. table.concat(counters, "."), { group, group .. "Bg" } } },
        virt_text_pos = "eol_right_align",
        hl_mode = level == 1 and "combine" or nil,
        priority = 1000,
      },
    }
  end
  return marks
end

return M
