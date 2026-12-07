local nx = { "n", "x" }
local map = vim.keymap.set

if vim.g.vscode then
  return {
    "vscode-neovim/vscode-multi-cursor.nvim",
    commit = "210d64a6d190383a81b8dcdf8779d357006f3a69",
    opts = { default_mappings = false },
    keys = {
      { "gb", function() require("vscode-multi-cursor").addSelectionToNextFindMatch() end,
        mode = nx, desc = "Add next selection" },
      { "<C-d>", function() require("vscode-multi-cursor").addSelectionToNextFindMatch() end,
        mode = nx, desc = "Add next selection" },
    },
  }
end

return {
  "jake-stewart/multicursor.nvim",
  commit = "c574bfc1f7e63dfea3e64b8453c9f7c660127238",
  config = function()
    local mc = require("multicursor-nvim")
    mc.setup()
    map("n", "gb", function()
      if mc.hasCursors() then
        mc.matchAddCursor(1)
      else
        vim.cmd.normal({ args = { "viw" }, bang = true })
      end
    end, { desc = "Select word or add next cursor" })
    map("x", "gb", function() mc.matchAddCursor(1) end, { desc = "Add next matching selection" })
    map(nx, "<C-d>", "gb", { remap = true, desc = "Add next matching selection" })
    map("n", "<leader><C-d>", "<C-d>", { desc = "Scroll down half a page" })
    map(nx, "<C-M-Up>", function() mc.lineAddCursor(-1) end, { desc = "Add cursor above" })
    map(nx, "<C-M-Down>", function() mc.lineAddCursor(1) end, { desc = "Add cursor below" })
    mc.addKeymapLayer(function(set)
      -- Visual Escape still returns to multi-cursor Normal mode.
      set("n", "<Esc>", function() mc.clearCursors() end)
    end)
  end,
}
