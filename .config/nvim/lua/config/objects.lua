local function lines(first, last)
  return {
    from = { line = first, col = 1 },
    to = { line = last, col = 1 },
    vis_mode = "V",
  }
end

local function entire(kind)
  local last = vim.fn.line("$")
  if kind == "a" then return lines(1, last) end
  local first = vim.fn.nextnonblank(1)
  if first > 0 then return lines(first, vim.fn.prevnonblank(last)) end
end

local function indentation(kind, id)
  local row = vim.fn.prevnonblank(".")
  if row == 0 then row = vim.fn.nextnonblank(1) end
  if row == 0 then return end

  local depth = vim.fn.indent(row)
  if depth == 0 then return lines(1, vim.fn.line("$")) end
  local function inside(line)
    return vim.fn.indent(line) >= depth or vim.fn.getline(line):match("^%s*$")
  end

  local first, last, bottom = row, row, vim.fn.line("$")
  while first > 1 and inside(first - 1) do first = first - 1 end
  while last < bottom and inside(last + 1) do last = last + 1 end
  if kind == "a" then first = math.max(1, first - 1) end
  if id == "I" then last = math.min(bottom, last + 1) end
  return lines(first, last)
end

return {
  "nvim-mini/mini.ai",
  config = function()
    -- Only expose these objects so existing word and incremental selections stay intact.
    require("mini.ai").setup({
      custom_textobjects = {
        i = indentation,
        I = indentation,
        e = entire,
        a = require("mini.ai").gen_spec.argument({ brackets = { "%b()", "%b[]" } }),
      },
      mappings = {
        inside = "<Plug>(objects-i)", around = "<Plug>(objects-a)",
        inside_next = "", around_next = "", inside_last = "", around_last = "",
        goto_left = "", goto_right = "",
      },
      search_method = "cover",
    })
    for _, keys in ipairs({ "ia", "aa", "ii", "ai", "aI", "ie", "ae" }) do
      local prefix, id = keys:sub(1, 1), keys:sub(2)
      vim.keymap.set({ "x", "o" }, keys, "<Plug>(objects-" .. prefix .. ")" .. id)
    end
  end,
}
