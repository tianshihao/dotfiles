local M = {}
local function before(a, b)
  return a[2] < b[2] or (a[2] == b[2] and a[3] < b[3])
end

local function ordered(a, b)
  if before(b, a) then return b, a end
  return a, b
end

local function select(a, b)
  vim.fn.setpos(".", a)
  vim.cmd.normal({ args = { "v" }, bang = true })
  vim.fn.setpos(".", b)
end

function M.expand()
  if vim.fn.mode() ~= "v" then return end
  local anchor, cursor = vim.fn.getpos("v"), vim.fn.getpos(".")
  local low, high = ordered(anchor, cursor)
  local best_low, best_high
  local esc = vim.keycode("<Esc>")
  vim.cmd.normal({ args = { esc }, bang = true })
  for _, object in ipairs({ "a'", 'a"', "a`", "a(", "a[", "a{", "a<", "at" }) do
    vim.fn.setpos(".", low)
    vim.cmd.normal({ args = { "v" .. object }, bang = true })
    local l, h = ordered(vim.fn.getpos("v"), vim.fn.getpos("."))
    vim.cmd.normal({ args = { esc }, bang = true })
    if (object == "a'" or object == 'a"' or object == "a`") and l[2] == h[2] then
      -- Vim's a-quote object can include neighboring whitespace; VSCodeVim doesn't.
      local text = vim.fn.getline(l[2]):sub(l[3], h[3])
      l[3] = l[3] + #text:match("^%s*")
      h[3] = h[3] - #text:match("%s*$")
    end
    if not before(low, l) and not before(h, high)
      and (before(l, low) or before(high, h))
      and (not best_low or (not before(l, best_low) and not before(best_high, h)))
    then
      best_low, best_high = l, h
    end
  end
  if best_low then
    if before(cursor, anchor) then select(best_high, best_low) else select(best_low, best_high) end
  else
    select(anchor, cursor)
  end
end

function M.search(direction)
  local mode = vim.fn.mode()
  local anchor, cursor = vim.fn.getpos("v"), vim.fn.getpos(".")
  local first = ordered(anchor, cursor)
  local parts = vim.fn.getregion(anchor, cursor, { type = mode, exclusive = vim.o.selection == "exclusive" })
  if #parts == 0 or (#parts == 1 and parts[1] == "") then return end
  local pattern = {}
  for i, part in ipairs(parts) do
    pattern[i] = vim.fn.escape(part, "\\" .. direction)
  end
  vim.cmd.normal({ args = { vim.keycode("<Esc>") }, bang = true })
  vim.fn.setpos(".", first)
  vim.api.nvim_feedkeys(direction .. "\\V" .. table.concat(pattern, "\\n") .. vim.keycode("<CR>"), "n", false)
end

return M
