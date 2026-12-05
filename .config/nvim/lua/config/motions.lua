local modes = { "n", "x", "o" }
local map = vim.keymap.set

local function setup_sneak()
  local cjk = require("cjk-motion")
  local sneak
  local function load_sneak()
    if not sneak then
      sneak = cjk.adapter("sneak")
      sneak.setup()
    end
    return sneak
  end
  local repeat_find = false
  vim.api.nvim_create_autocmd("User", {
    pattern = "SneakEnter",
    callback = function()
      load_sneak()
      repeat_find = false
    end,
  })

  -- Sneak adds a fallback when the comma key is already mapped.
  for _, mode in ipairs(modes) do
    if vim.fn.maparg("\\", mode) == "<Plug>Sneak_," then vim.keymap.del(mode, "\\") end
  end

  for _, key in ipairs({ "f", "F" }) do
    map(modes, key, "<Plug>Sneak_" .. key)
    map(modes, "<M-" .. key .. ">", function() return load_sneak().literal(key) end,
      { expr = true, desc = "Find literal character" })
  end
  for _, key in ipairs({ "t", "T" }) do
    local function till()
      repeat_find = true
      return "<Plug>(CjkMotion-" .. key .. ")"
    end
    map("n", "<M-" .. key .. ">", till, { expr = true })
    map("o", key, till, { expr = true })
  end
  for _, key in ipairs({ ";", "," }) do
    map(modes, key, function()
      return repeat_find and "<Plug>(CjkMotion-" .. key .. ")" or "<Plug>Sneak_" .. key
    end, { expr = true, desc = "Repeat character search" })
  end

  -- Visual t/T delete like the local VSCodeVim mappings.
  map("x", "t", "x")
  map("x", "T", "X")
end


return {
  {
    "justinmk/vim-sneak",
    dependencies = { "tianshihao/cjk-motion.nvim", "tpope/vim-repeat" },
    init = function()
      vim.g["sneak#f_reset"] = 0
      vim.g["sneak#t_reset"] = 0
      map("x", "S", "<Plug>Sneak_S")
    end,
    config = setup_sneak,
  },
}
