-- VSCodeVim-style tag entry: '>' replaces attributes, Enter keeps old ones.
local M = {}

local function read_tag()
  local input = require("nvim-surround.input")
  local chars = {}
  while true do
    vim.api.nvim_echo({ { "Tag ( > to finish, Enter to keep attributes): " .. table.concat(chars) } }, false, {})
    local char = input.get_char()
    if not char or char == "\r" or char == ">" then
      vim.api.nvim_echo({ { "" } }, false, {})
      if not char then return end
      local name, attrs = vim.trim(table.concat(chars)):match("^([%w_:%-%.]+)(.*)$")
      if name and (attrs == "" or attrs:match("^%s")) then return name, attrs, char == "\r" end
      return
    end
    if char == "\b" or char == "\127" or char == vim.keycode("<BS>") then
      table.remove(chars)
    elseif #char > 0 and char:byte() >= 32 and char:byte() ~= 128 then
      chars[#chars + 1] = char
    end
  end
end

local function pair(name, attrs)
  return { { "<" .. name .. attrs .. ">" }, { "</" .. name .. ">" } }
end

local function surrounding_attributes(config)
  local sel = config.get_selection({ motion = "at" })
  if not sel then return "" end
  local text = table.concat(require("nvim-surround.buffer").get_text(sel), "\n")
  return text:match("^<[%w_:%-%.]+([^>]*)>") or ""
end

function M.spec()
  local config = require("nvim-surround.config")
  local tag = {
    add = function()
      local name, attrs = read_tag()
      if name then return pair(name, attrs) end
    end,
    find = function() return config.get_selection({ motion = "at" }) end,
    delete = "^(%b<>)().-(%b<>)()$",
    change = {
      target = "^(%b<>)().-(%b<>)()$",
      replacement = function()
        local key = require("nvim-surround.input").get_char()
        if not key then return end
        if key ~= "t" and key ~= "<" then return config.get_delimiters(key, false) end
        local name, attrs, keep = read_tag()
        if name then
          if keep and attrs == "" then attrs = surrounding_attributes(config) end
          return pair(name, attrs)
        end
      end,
    },
  }
  return { t = tag, ["<"] = tag }
end

return M
