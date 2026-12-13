-- Extra decorations alongside render-markdown's inline heading blocks.
local M = { extends = true }
local heading_query

-- Underline position belongs to the UI/font. Draw the edge against the
-- neighboring row instead, leaving the heading's entire cell height intact.
local function edge(marks, context, anchor, adjacent, above)
  local buf = context.buf
  local glyph = above and "▁" or "▔"
  if vim.g.GuiLoaded == 1 or vim.g.neovide then
    -- Sarasa's scan lines are thinner than an eighth of a GUI cell.
    glyph = above and "⎽" or "⎺"
  end
  local line = { { glyph:rep(vim.o.columns), "RenderMarkdownH1Border" } }
  local empty = adjacent >= 0 and adjacent < vim.api.nvim_buf_line_count(buf)
    and vim.api.nvim_buf_get_lines(buf, adjacent, adjacent + 1, false)[1] == ""
  -- Reserve a blank row just as the plugin does for table borders. Never
  -- paint over following text, or insert a newline in the Markdown source.
  if empty and context.used:take(adjacent) then
    marks[#marks + 1] = {
      start_row = adjacent, start_col = 0, conceal = "head_border",
      opts = { virt_text = line, virt_text_pos = "overlay" },
    }
  else
    marks[#marks + 1] = {
      start_row = anchor, start_col = 0, conceal = "head_background",
      opts = { virt_lines = { line }, virt_lines_above = above },
    }
  end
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
        -- Setext's underline row is concealed. Anchor virtual lines on the
        -- last visible text row, but look for free space after the marker.
        local last = marker:start()
        edge(marks, native, setext and last - 1 or last, last + 1, false)
        if vim.g.markdown_h1_overline then edge(marks, native, row, row - 1, true) end
      end
    end
    marks[#marks + 1] = {
      start_row = row, start_col = col, conceal = "head_icon",
      opts = {
        virt_text = { { "§ " .. table.concat(counters, "."), { group, group .. "Bg" } } },
        virt_text_pos = "eol_right_align",
        priority = 1000,
      },
    }
  end
  return marks
end

return M
