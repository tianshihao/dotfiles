-- VS Code indexes the original document, while Neovim's grid has already
-- removed concealed characters. Project render-markdown's marks onto source
-- ranges, keeping the grid unchanged (including on lines with wide text).
local M = {}
local api = vim.api
local Context = require("render-markdown.request.context")
local theme = require("config.markdown_theme")
local views = setmetatable({}, { __mode = "k" })

-- Only structured decoration data crosses the bridge. Editor ranges use UTF-16.
local decorate = [[
  const { uri, buf, first, last, editing, groups, inserts, hidden, tables, labels } = args;
  const { window, Range } = vscode;
  const key = Symbol.for("dotfiles.render-markdown");
  const state = globalThis[key] ??= { types: new Map(), views: new WeakMap() };
  // Restarting the Neovim backend can leave the extension host running.
  // Install each listener only once and let it use the current view data.
  if (!state.sync) {
    window.onDidChangeTextEditorVisibleRanges(e => state.sync(e.textEditor, e.visibleRanges));
  }
  if (!state.editListener) {
    state.editListener = vscode.workspace.onDidChangeTextDocument(({document, contentChanges}) => {
      // VS Code moves live decorations with edits. Even if a new range has
      // the same coordinates as before, reapply it when its text was edited.
      for (const ed of window.visibleTextEditors) {
        if (ed.document !== document) continue;
        const sent = state.views.get(ed)?.sent;
        if (!sent) continue;
        for (const {range, text} of contentChanges) {
          if (!range.isSingleLine || text.includes("\n")) {
            sent.clear();
            break;
          }
          const row = range.start.line;
          for (const [type, entry] of sent) {
            if (entry.ranges.some(item => {
              const r = item.range ?? item;
              return r.start.line <= row && r.end.line >= row;
            })) sent.delete(type);
          }
        }
      }
    });
  }
  if (!state.splitListener) {
    // VS Code can scroll away from the Neovim cursor without moving it.
    state.sync = (ed, ranges) => {
      const view = state.views.get(ed);
      if (!view || !ranges.length) return;
      const a = ranges[0].start.line;
      const b = Math.min(ed.document.lineCount - 1, ranges[ranges.length - 1].end.line);
      clearTimeout(view.timer);
      if (a >= view.first && b <= view.last) return;
      view.timer = setTimeout(() => {
        if (state.views.get(ed) !== view) return;
        // One Neovim buffer can be visible in multiple groups. Request all
        // those ranges together so scrolling one split cannot clear another.
        let top = a, bottom = b;
        for (const other of window.visibleTextEditors) {
          if (other.document !== ed.document) continue;
          for (const range of other.visibleRanges) {
            top = Math.min(top, range.start.line);
            bottom = Math.max(bottom, range.end.line);
          }
        }
        const code = "require('config.markdown_vscode').scroll(" + [view.buf,top,bottom].join(",") + ")";
        vscode.commands.executeCommand("vscode-neovim.lua", code);
      }, 100);
    };
    state.splitListener = window.onDidChangeVisibleTextEditors(editors => {
      // Splitting an existing document need not send a BufWinEnter event.
      for (const editor of editors) {
        if (state.views.has(editor)) continue;
        const source = editors.find(other => other.document === editor.document && state.views.has(other));
        if (source) state.views.get(source).draw?.(editor);
      }
    });
    vscode.workspace.onDidChangeConfiguration(event => {
      for (const ed of window.visibleTextEditors) {
        const view = state.views.get(ed);
        if (view?.layout && ["editor.wordWrap", "editor.wordWrapColumn", "editor.letterSpacing"]
              .some(key => event.affectsConfiguration(key, ed.document))) view.layout();
      }
    });
  }
  if (groups && state.palette !== args.palette) {
    for (const type of state.types.values()) type.dispose();
    state.types.clear();
    state.views = new WeakMap();
    state.palette = args.palette;
  }
  const { types, views } = state;
  // All Markdown bands, rules and section labels share the same right edge.
  // The column cap only applies to the two column-based wrapping modes.
  function markdownEdge(document) {
    const config = vscode.workspace.getConfiguration("editor", document);
    const mode = config.get("wordWrap");
    const columns = config.get("wordWrapColumn");
    const spacing = config.get("letterSpacing", 0);
    const pane = "100cqw - 2ch";
    if ((mode !== "wordWrapColumn" && mode !== "bounded") || !Number.isInteger(columns)) return pane;
    const extra = Number.isFinite(spacing) ? columns * spacing : 0;
    return "min(" + pane + ", " + columns + "ch + " + extra + "px)";
  }
  function draw(editor) {
    const old = views.get(editor);
    const used = new Set();
    const pending = new Map();
    const sent = new Map();
    function decoration(style) {
      const id = JSON.stringify(style);
      if (!types.has(id)) types.set(id, window.createTextEditorDecorationType({
        ...style, rangeBehavior: vscode.DecorationRangeBehavior.ClosedClosed
      }));
      const type = types.get(id);
      used.add(type);
      return type;
    }
    function apply(style, ranges) {
      if (!ranges.length) return;
      const type = decoration(style);
      if (!pending.has(type)) pending.set(type, []);
      for (const range of ranges) pending.get(type).push(range);
    }
    if (groups) {
      // Keep a light palette legible even if the VS Code workbench is dark.
      // Scope the background to this rendered Markdown document.
      if (args.base) {
        const end = editor.document.lineAt(editor.document.lineCount - 1).range.end;
        apply({ ...args.base, isWholeLine: true }, [new Range(0, 0, end.line, end.character)]);
      }
      const edge = markdownEdge(editor.document);
      for (const {style, ranges} of groups) {
        // The whole-line overlay has an inline width of 100%. Constrain it
        // without changing the document, the glyphs or Monaco's line breaks.
        const band = style.isWholeLine ? { ...style, border: "none; max-width:calc(" + edge +
          "); .editor-scrollable:has(&) { container-type:inline-size; }" } : style;
        apply(band, ranges.map(([r,a,s,b]) => new Range(r,a,s,b)));
      }
      // Monaco exposes source positions, not the width of a pane or its
      // soft-wrapped rows. Measure the pane in CSS. The EOL decoration lives
      // only on the last visual row and takes no space in the wrap calculation.
      if (labels.length) {
        const ends = [];
        for (const [r, label] of labels) {
          if (r === editing || r >= editor.document.lineCount) continue;
          const end = editor.document.lineAt(r).range.end;
          ends.push({ range: new Range(end,end), renderOptions: { after: {
            ...label, width: "max(0px, calc(" + edge + " - 100% - 1ch))",
            textDecoration: "none; position:absolute; left:calc(100% + 1ch); text-align:right; " +
                            "white-space:pre; overflow:hidden; text-overflow:ellipsis; pointer-events:none"
          } } });
        }
        apply({after: {fontStyle:"normal"}}, ends);
      }
      const cjk = /[\u3000-\u9fff\uac00-\ud7a3\uff01-\uff60]+/g;
      const wide = [];
      for (const r of tables) {
        if (r === editing || r >= editor.document.lineCount) continue;
        // CJK fallback glyphs occupy 1em, but the table expects two cells.
        for (const m of editor.document.lineAt(r).text.matchAll(cjk))
          wide.push(new Range(r,m.index,r,m.index+m[0].length));
      }
      apply({letterSpacing:"calc(2ch - 1em)"}, wide);
      const narrow = [], full = [];
      for (const [r,a,b] of hidden) {
        if (r === editing || r >= editor.document.lineCount) continue;
        let start = a;
        for (const m of editor.document.lineAt(r).text.slice(a,b).matchAll(cjk)) {
          if (start < a+m.index) narrow.push(new Range(r,start,r,a+m.index));
          start = a+m.index+m[0].length;
          full.push(new Range(r,a+m.index,r,start));
        }
        if (start < b) narrow.push(new Range(r,start,r,b));
      }
      apply({opacity:"0",letterSpacing:"-1ch",textDecoration:"none"}, narrow);
      apply({opacity:"0",letterSpacing:"-1em",textDecoration:"none"}, full);
      apply({}, inserts.filter(([r]) => r !== editing).map(([r,c,before]) => ({
        range: new Range(r,c,r,c), renderOptions: { before }
      })));
      function layout() {
        draw(editor);
        // A different wrap column creates new decoration types. Release the
        // old ones once no visible editor is using them.
        for (const [id, type] of types) {
          if (!window.visibleTextEditors.some(ed => views.get(ed)?.used.has(type))) {
            type.dispose();
            types.delete(id);
          }
        }
      }
      views.set(editor, {buf,first,last,used,sent,layout,draw});
      for (const [type, ranges] of pending) {
        const signature = JSON.stringify(ranges);
        sent.set(type, {signature,ranges});
        if (old?.sent?.get(type)?.signature !== signature) editor.setDecorations(type, ranges);
      }
      // A redraw during a fast scroll can cancel the previous viewport timer.
      globalThis[key].sync(editor, editor.visibleRanges);
    } else views.delete(editor);
    if (old) {
      clearTimeout(old.timer);
      for (const type of old.used) if (!used.has(type)) editor.setDecorations(type, []);
    }
  }
  for (const editor of window.visibleTextEditors) {
    if (editor.document.uri.toString() === uri) draw(editor);
  }
]]

local function color(n)
  if n then return ("#%06x"):format(n) end
end

local function style(groups, whole)
  local result = {}
  if whole then result.isWholeLine = true end
  for _, name in ipairs(type(groups) == "table" and groups or { groups }) do
    local hl = api.nvim_get_hl(0, { name = name, link = false })
    result.color = color(hl.fg) or result.color
    result.backgroundColor = color(hl.bg) or result.backgroundColor
    if hl.bold then result.fontWeight = "bold" end
    if hl.italic then result.fontStyle = "italic" end
    if name:match("^RenderMarkdownH%dBg$") or name == "RenderMarkdownCodeBorder" then
      -- Only the width-limited band paints the background, never an icon
      -- or a label extending past its edge.
      if not whole then
        result.backgroundColor = nil
      elseif name == "RenderMarkdownH1Bg" then
        result.borderColor = color(hl.sp)
        result.borderStyle = "solid"
        result.borderWidth = vim.g.markdown_h1_overline and "2px 0" or "0 0 2px 0"
      end
    elseif hl.underline then
      result.textDecoration = "underline"
    end
    if hl.strikethrough then result.textDecoration = "line-through" end
  end
  return result
end

-- Reuse the runtime queries for delimiter pairs, escapes, nesting and links.
local function syntax(ctx, language, marks)
  local query = vim.treesitter.query.get(language, "highlights")
  Context.get(ctx.buf).view:query(ctx.root, query, function(id, node, data)
    local name = query.captures[id]
    local r, a, s, b = node:range()
    local opts = { end_row = s, end_col = b }
    if language == "markdown_inline" and data.conceal then
      opts.conceal = data.conceal
    elseif name:match("^markup%.heading") or name == "markup.quote"
      or (language == "markdown_inline" and name:match("^markup%.")) then
      opts.hl_group = "@" .. name .. "." .. language
    else
      return
    end
    table.insert(marks, { start_row = r, start_col = a, opts = opts })
  end)
end

local function project(view, marks)
  local buf, lines = view.buf, {}
  local function line(row)
    if not lines[row] then lines[row] = api.nvim_buf_get_lines(buf, row, row + 1, false)[1] or "" end
    return lines[row]
  end
  local function col(row, byte)
    return vim.str_utfindex(line(row), "utf-16", byte, false)
  end
  local groups, tables, positions = {}, {}, {}
  local function highlight(name, r, a, s, b, whole)
    if not groups[name] then
      groups[name] = { style = style(name, whole), ranges = {} }
      if name == "RenderMarkdownDash" then
        groups[name].style = { isWholeLine = true, borderColor = groups[name].style.color,
          borderStyle = "solid", borderWidth = "0 0 1px 0" }
      end
      if next(groups[name].style) then table.insert(view.groups, groups[name]) end
    end
    table.insert(groups[name].ranges, { r, col(r, a), s, col(s, b) })
  end
  local function insert(r, a, text, hl)
    -- Coalesce padding with the icon at the same column. VS Code does not
    -- guarantee the order of multiple before decorations at one position.
    local key = r .. ":" .. a
    local previous = positions[key]
    if previous and text:match("^ +$") then
      previous.contentText = ("\u{a0}"):rep(#text) .. previous.contentText
      return
    end
    local before = style(hl)
    before.contentText = text:gsub(" ", "\u{a0}")
    positions[key] = before
    table.insert(view.inserts, { r, col(r, a), before })
  end

  -- The Setext marker line is concealed by Neovim. Do not draw a second
  -- band and rule on its otherwise empty source line in VS Code.
  local concealed_lines, shaded = {}, {}
  for _, mark in ipairs(marks) do
    if mark.opts.conceal_lines then concealed_lines[mark.start_row] = true end
    if mark.opts.hl_eol then shaded[mark.start_row] = true end
  end
  for _, mark in ipairs(marks) do
    local o, r, a = mark.opts, mark.start_row, mark.start_col
    local s, b = o.end_row or r, o.end_col
    local kind, chunks = mark.conceal, o.virt_text
    if concealed_lines[r] then
      chunks = nil
    elseif o.hl_eol then
      highlight(o.hl_group, r, 0, r, 0, true)
    elseif o.hl_group and b then
      highlight(o.hl_group, r, a, s, b, false)
      if o.hl_group == "@markup.quote.markdown" then
        -- Use the block, not just '>' markers, so continuation lines are
        -- included. Its end row can contain the next list item's indentation.
        -- Nested quotes share one fill. Headings and code keep their own.
        local last = math.min(view.last, math.max(r, s - 1))
        for row = math.max(view.first, r), last do
          if not shaded[row] and not concealed_lines[row] then
            highlight("RenderMarkdownQuoteBg", row, 0, row, 0, true)
            shaded[row] = true
          end
        end
      end
    end
    local hide = o.conceal
    if chunks then
      local text, hl = chunks[1][1], chunks[1][2]
      if o.virt_text_pos == "eol_right_align" then
        if r >= view.first and r <= view.last then
          local label = style(hl)
          label.contentText = text
          table.insert(view.labels, { r, label })
        end
        text = ""
      elseif kind == "code_language" or kind == "code_border" then
        if kind == "code_border" then text = "" end
        b, hide = #line(r), ""
      elseif kind == "dash" then
        highlight("RenderMarkdownDash", r, 0, r, 0, true)
        text, b, hide = "", #line(r), ""
      elseif kind == "callout" then
        if hide then text = text:match("^%S+") end
        hide = ""
      elseif kind == "check_icon" then
        -- Custom checkboxes may split padding into a separate inline mark.
        -- Only the overlay replaces source text. Never hide task body text.
        if o.virt_text_pos == "overlay" then
          if chunks[2] then text = text .. chunks[2][1] end
          b, hide = a + 3, ""
        elseif text:match("^ +$") then
          text = "" -- the custom marker already retains its separating space
        end
      elseif o.virt_text_pos == "overlay" then
        if kind == "table_border" then
          tables[r] = true
          b = b or #line(r)
        else
          b = a + vim.fn.strdisplaywidth(text)
        end
        hide = ""
      end
      if text ~= "" then insert(r, a, text, hl) end
    end
    if hide and b and s == r and b > a then
      table.insert(view.hidden, { r, col(r, a), col(r, b) })
      if hide ~= "" then insert(r, a, hide) end
    end
  end
  view.tables = vim.tbl_keys(tables)
end

-- Parse the editor viewport with a margin so normal scrolling needs no RPC.
local function parse(ctx)
  local buf = ctx.buf
  local context, parser = Context.get(buf), vim.treesitter.get_parser(buf)
  local rows = vim.b[buf].markdown_view or context.view.ranges[1]
  local bottom = api.nvim_buf_line_count(buf) - 1
  local prefetch_rows = 80
  local first = math.max(0, math.min(rows[1], bottom) - prefetch_rows)
  local last = math.min(bottom, rows[2] + prefetch_rows)
  local view = { buf = buf, first = first, last = last, groups = {}, hidden = {}, inserts = {}, labels = {} }
  view.palette = theme.id
  if not theme.is_night then
    view.base = { color = color(theme.current.fg), backgroundColor = color(theme.current.bg) }
  end
  local original = context.view.ranges
  context.view.ranges = { { first, last + 1 } }
  parser:parse({ first, last + 1 })
  local marks = {}
  local function collect(c, language)
    vim.list_extend(marks, require("render-markdown.handler." .. language).parse(c))
    syntax(c, language, marks)
  end
  local inline = parser:children().markdown_inline
  if inline then
    for _, tree in pairs(inline:trees()) do
      if context.view:overlaps(tree:root()) then
        collect({ buf = buf, root = tree:root() }, "markdown_inline")
      end
    end
  end
  collect(ctx, "markdown")
  vim.list_extend(marks, require("config.markdown_heading_details").parse(ctx))
  context.view.ranges = original
  project(view, marks)
  views[context] = view
  return {}
end

-- A theme change doesn't edit the buffer, so cached decorations must be rebuilt.
function M.refresh()
  local manager = require("render-markdown.core.manager")
  local seen = {}
  for _, win in ipairs(api.nvim_list_wins()) do
    local buf = api.nvim_win_get_buf(win)
    if not seen[buf] and manager.attached(buf) and vim.b[buf].vscode_uri then
      seen[buf] = true
      require("render-markdown").render({ buf = buf, win = win })
    end
  end
end

function M.scroll(buf, first, last)
  if not api.nvim_buf_is_loaded(buf) or not vim.b[buf].vscode_uri
    or not require("render-markdown.core.manager").attached(buf) then return end
  vim.b[buf].markdown_view = { first, last }
  require("render-markdown").render({ buf = buf })
end

function M.configure(opts)
  -- The plugin's leading-edge throttle can miss the last key before Esc.
  -- The editor bridge already skips unchanged decoration groups.
  opts.debounce = 0
  opts.change_events = { "BufWinEnter" }
  -- Inline injections must be processed before block layout (tables, callouts).
  opts.custom_handlers = {
    markdown = { parse = parse },
    markdown_inline = { parse = function() return {} end },
  }
  opts.on = {
    render = function(ev)
      local view = views[Context.get(ev.buf)]
      local uri = vim.b[ev.buf].vscode_uri
      if not view or not uri then return end
      local editing = vim.fn.mode() == "i" and api.nvim_win_get_cursor(ev.win)[1] - 1 or -1
      if view.editing == editing then return end
      view.editing, view.uri = editing, uri
      require("vscode").eval_async(decorate, { args = view })
    end,
    clear = function(ev)
      local ok, context = pcall(Context.get, ev.buf)
      local view = ok and views[context]
      -- render-markdown clears extmarks between parse() and on.render().
      -- A fresh view hasn't been sent yet. Keep the previous frame visible
      -- until its replacement arrives. A standalone disable still clears it.
      if view and view.editing == nil then return end
      if view then view.editing = nil end
      local uri = vim.b[ev.buf].vscode_uri
      if uri then require("vscode").eval_async(decorate, { args = { uri = uri } }) end
    end,
  }
end

return M
