local modes = { "n", "x", "o" }
local map = vim.keymap.set

local function setup_sneak()
  -- Keep the default Sneak search keys in Normal mode, not Visual mode.
  for key, rhs in pairs({ s = "<Plug>Sneak_s", Z = "<Plug>Sneak_S" }) do
    if vim.fn.maparg(key, "x") == rhs then
      vim.keymap.del("x", key)
    end
  end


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
end

local function easymotion_keys()
  local keys = {}
  local function bind(suffix, rhs, mode)
    keys[#keys + 1] = { "<leader><leader>" .. suffix, rhs, mode = mode or modes, silent = true, desc = "EasyMotion " .. suffix }
  end
  local function search(key)
    local suffix = key:sub(1, 2) == "bd" and "<leader>" .. key or key
    bind(suffix, function()
      return require("cjk-motion").adapter("easymotion").mapping(key)
    end)
    keys[#keys].expr = true
  end
  for _, key in ipairs({ "w", "b", "e", "ge", "j", "k" }) do
    bind(key, "<Plug>(easymotion-" .. key .. ")")
  end
  for _, key in ipairs({ "s", "f", "F", "t", "T" }) do
    search(key)
    search("2" .. key)
  end
  search("/")
  search("bdt")
  search("bd2t")
  for key, motion in pairs({ bdw = "bd-w", bde = "bd-e", bdjk = "bd-jk", j = "jumptoanywhere" }) do
    bind("<leader>" .. key, "<Plug>(easymotion-" .. motion .. ")")
  end
  for key, direction in pairs({ l = 0, h = 1 }) do
    bind(key, (":<C-u>call EasyMotion#JumpToAnywhere(0,%d)<CR>"):format(direction), { "n", "o" })
    bind(key, ("<Esc>:<C-u>call EasyMotion#JumpToAnywhere(1,%d)<CR>"):format(direction), "x")
  end
  return keys
end

return {
  {
    "justinmk/vim-sneak",
    dependencies = { "tianshihao/cjk-motion.nvim", "tpope/vim-repeat" },
    init = function()
      vim.g["sneak#f_reset"] = 0
      vim.g["sneak#t_reset"] = 0
    end,
    config = setup_sneak,
  },
  {
    "easymotion/vim-easymotion",
    keys = easymotion_keys(),
    init = function()
      vim.g.EasyMotion_do_mapping = 0
      vim.g.EasyMotion_keys = "hklyuiopnm,qwertzxcvbasdgjf;"
      vim.g.EasyMotion_smartcase = 1
    end,
  },
}
