-- The VS Code backend clears Normal and several syntax groups. Resolve the
-- palette in standalone Neovim and share only RGB values, never editor text.
local M = {}
local api, uv = vim.api, vim.uv
local path = vim.fn.stdpath("state") .. "/markdown-palette.json"

-- Keep the existing Night Owl styling, including its custom heading bands.
local night = {
  fg = 0xd6deeb, bg = 0x021727, strong = 0xc5e478, italic = 0xc792ea,
  raw = 0x80cbc4, url = 0xff869a, link = 0x82b1ff, quote = 0xffcb8b,
  heading = 0x82b1ff, code = 0x102b3e, inline = 0x17364a, fallback = 0xb4dfff,
  mark = 0xffeb95, mark_bg = 0x514321, bullet = 0x89ddff, checked = 0x7fdbca,
  unchecked = 0xffcb8b, todo = 0xc792ea, dash = 0x6589a3, row = 0x82a7be,
  info = 0x8cf8f7, hint = 0xa6dbff, success = 0xb3f6c0, warn = 0xfce094, error = 0xef5350,
  h1 = 0x82b1ff, h2 = 0xc792ea, h3 = 0xb3f6c0, h4 = 0xfce094, h5 = 0xf78c6c, h6 = 0x8cf8f7,
  bg1 = 0x24435c, bg2 = 0x382f50, bg3 = 0x203e36, bg4 = 0x413822, bg5 = 0x432e30, bg6 = 0x153842,
}

local function mix(a, b, amount)
  local rgb = 0
  for _, divisor in ipairs({ 65536, 256, 1 }) do
    local x, y = math.floor(a / divisor) % 256, math.floor(b / divisor) % 256
    rgb = rgb + math.floor(x + (y - x) * amount + 0.5) * divisor
  end
  return rgb
end

-- Derive the quote tint locally so existing shared palettes still work.
function M.quote_background(p)
  return mix(p.bg, p.quote, 0.08)
end

local function luminance(rgb)
  local function linear(byte)
    local c = byte / 255
    return c <= 0.04045 and c / 12.92 or ((c + 0.055) / 1.055) ^ 2.4
  end
  return 0.2126 * linear(math.floor(rgb / 65536)) + 0.7152 * linear(math.floor(rgb / 256) % 256)
    + 0.0722 * linear(rgb % 256)
end

local function resolve(name)
  if name == "night-owl" then return night end
  local function get(group)
    return api.nvim_get_hl(0, { name = group, link = false, create = false })
  end
  local normal = get("Normal")
  local bg = normal.bg or (vim.o.background == "light" and 0xffffff or 0x101010)
  local fg = normal.fg or (luminance(bg) > 0.4 and 0x202020 or 0xe0e0e0)
  local base = luminance(bg) + 0.05
  local function accent(...)
    for _, group in ipairs({ ... }) do
      local color = get(group).fg
      if color and color ~= fg then
        local light = luminance(color) + 0.05
        if math.max(light, base) / math.min(light, base) >= 3 then return color end
      end
    end
    return fg
  end

  -- Query generic captures, not the language-specific groups we override.
  local p = {
    fg = fg, bg = bg,
    strong = accent("@markup.strong", "String", "DiagnosticOk", "Function"),
    italic = accent("@markup.italic", "Keyword", "Type"),
    raw = accent("@markup.raw", "Number", "Constant"),
    url = accent("@markup.link.url", "Underlined", "Function"),
    link = accent("@markup.link.label", "Underlined", "Function"),
    quote = accent("@markup.quote", "Type", "Comment"),
    heading = accent("@markup.heading", "Title", "Function"),
    code = mix(bg, fg, 0.065), inline = mix(bg, fg, 0.11), fallback = fg,
    mark = accent("Number", "Constant"), bullet = accent("Special", "Keyword"),
    checked = accent("String", "DiagnosticOk"), unchecked = accent("Number", "Type"),
    todo = accent("Keyword", "Type"), dash = mix(bg, fg, 0.52), row = mix(bg, fg, 0.68),
    info = accent("Keyword", "DiagnosticInfo"), hint = accent("Type", "DiagnosticHint"),
    success = accent("String", "DiagnosticOk"), warn = accent("Number", "DiagnosticWarn"),
    error = accent("DiagnosticError", "ErrorMsg", "Function"),
  }
  p.mark_bg = mix(bg, p.mark, 0.16)
  for i, color in ipairs({ p.heading, p.hint, p.success, p.warn, p.italic, p.raw }) do
    p["h" .. i] = color
    p["bg" .. i] = mix(bg, color, 0.14)
  end
  return p
end

local function read()
  local file = io.open(path, "r")
  if not file then return end
  local data = file:read(4096)
  file:close()
  local ok, p = pcall(vim.json.decode, data)
  if not ok or type(p) ~= "table" then return end
  for key in pairs(night) do
    local n = p[key]
    if type(n) ~= "number" or n < 0 or n > 0xffffff or n % 1 ~= 0 then return end
  end
  return p
end

local function publish()
  -- Headless jobs and tests must not overwrite an interactive session's theme.
  if #api.nvim_list_uis() == 0 or vim.deep_equal(M.current, read()) then return end
  local tmp = path .. "." .. vim.fn.getpid()
  if vim.fn.writefile({ vim.json.encode(M.current) }, tmp) == 0 then
    if not uv.fs_rename(tmp, path) then uv.fs_unlink(tmp) end
  end
end

function M.setup(group, apply)
  local function update(p)
    M.current = p
    M.is_night = vim.deep_equal(p, night)
    M.id = vim.fn.sha256(vim.json.encode(p))
    apply(p)
  end
  if not vim.g.vscode then
    update(resolve(vim.g.colors_name))
    api.nvim_create_autocmd("ColorScheme", {
      group = group,
      callback = function(ev)
        update(resolve(ev.match))
        if vim.v.vim_did_enter == 1 then publish() end
      end,
    })
    api.nvim_create_autocmd({ "VimEnter", "UIEnter" }, { group = group, callback = publish })
    return
  end

  update(read() or night)
  api.nvim_create_autocmd("ColorScheme", { group = group, callback = function() apply(M.current) end })
  local watcher = assert(uv.new_fs_poll())
  watcher:start(path, 500, vim.schedule_wrap(function(err)
    if err then return end
    local p = read()
    if not p or vim.deep_equal(M.current, p) then return end
    update(p)
    local bridge = package.loaded["config.markdown_vscode"]
    if bridge then bridge.refresh() end
  end))
  watcher:unref()
  api.nvim_create_autocmd("VimLeavePre", { group = group, callback = function() watcher:close() end })
end

return M
