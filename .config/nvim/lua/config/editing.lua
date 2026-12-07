local map = vim.keymap.set

return {
  {
    "kylechui/nvim-surround",
    config = function()
      require("nvim-surround").setup({ surrounds = require("config.surround_tags").spec() })
    end,
    init = function()
      vim.g.nvim_surround_no_visual_mappings = true
      map("x", "S", "<Plug>(nvim-surround-visual)", { desc = "Surround selection" })
      map("x", "gS", "<Plug>(nvim-surround-visual)", { desc = "Surround selection" })
    end,
  },
  {
    "gbprod/substitute.nvim",
    config = function()
      local substitute = require("substitute")
      substitute.setup()
      map("n", "<leader>R", substitute.operator, { desc = "Replace with register" })
      map("n", "<leader>RR", substitute.line, { desc = "Replace line with register" })
      map("x", "<leader>R", substitute.visual, { desc = "Replace selection with register" })
    end,
  },
  {
    "numToStr/Comment.nvim",
    config = function()
      require("Comment").setup({ mappings = false })
      map("n", "gC", "<Plug>(comment_toggle_blockwise)", { desc = "Toggle block comment" })
      map("x", "gC", "<Plug>(comment_toggle_blockwise_visual)", { desc = "Toggle block comment" })
    end,
  },
}
