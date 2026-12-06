local group = vim.api.nvim_create_augroup("EditingFeedback", { clear = true })

vim.api.nvim_create_autocmd("TextYankPost", {
  group = group,
  callback = function()
    vim.hl.on_yank({ timeout = 300, higroup = "YankFlash" })
  end,
})

local function yank_color()
  vim.api.nvim_set_hl(0, "YankFlash", { bg = "#faf0aa", fg = "#011627" })
end

yank_color()
vim.api.nvim_create_autocmd("ColorScheme", { group = group, callback = yank_color })

vim.api.nvim_create_autocmd({ "InsertEnter", "InsertLeave" }, {
  group = group,
  callback = function(event)
    if (vim.g.vscode and vim.bo.buftype == "acwrite") or (vim.wo.number and vim.bo.buftype == "") then
      vim.wo.relativenumber = event.event == "InsertLeave"
    end
  end,
})
