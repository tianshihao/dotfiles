local map = vim.keymap.set
local nx = { "n", "x" }

map("i", "<C-c>", "<Esc>")
map("i", "<C-j>", "<CR>")
map("i", "<C-k>", "<Esc>O")
for key, text in pairs({
  e = "_", d = "-", f = "=", a = "+", q = "!", s = "|", [","] = "<lt>", ["."] = ">",
}) do
  map("i", "<C-" .. key .. ">", text)
end

map(nx, "t", "x")
map(nx, "T", "X")
map(nx, "M", "J")
map(nx, "<C-n>", "<Cmd>nohlsearch<CR>")
map("n", "Y", "yy")
map("n", ">", ">>")
map("n", "<", "<<")
map("x", "<C-r>", '"')
map("x", "<leader>r", '"', { desc = "Select register" })
map("x", "zz", "<Esc>ZZ")
map("x", "zq", "<Esc>ZQ")
map("x", "af", function() require("config.expand_selection").expand() end, { desc = "Expand selection to enclosing delimiters" })
map("x", "*", function() require("config.expand_selection").search("/") end, { desc = "Search forward for selection" })
map("x", "#", function() require("config.expand_selection").search("?") end, { desc = "Search backward for selection" })

-- Keep default Neovim LSP variants on leader keys so gr can show references directly.
for _, mode in ipairs(nx) do
  for _, mapping in ipairs(vim.api.nvim_get_keymap(mode)) do
    if mapping.lhs:match("^gr[aitnrx]$") and (mapping.desc or ""):match("^vim%.lsp%.") then
      local alias = "<leader>l" .. mapping.lhs:sub(3)
      if vim.fn.maparg(alias, mode) == "" then
        map(mode, alias, mapping.callback, { desc = mapping.desc })
      end
      vim.keymap.del(mode, mapping.lhs)
    end
  end
end

if vim.g.vscode then
  require("config.vscode")
  return
end

map("n", "gh", vim.lsp.buf.hover, { desc = "Show hover information" })
map("n", "<leader>lr", vim.lsp.buf.references, { desc = "Show references" })
map("n", "gr", function() vim.lsp.buf.references() end, { desc = "Show references" })
for key, target in pairs({ gd = "definition", gD = "declaration", gi = "implementation" }) do
  map("n", key, function()
    if #vim.lsp.get_clients({ bufnr = 0, method = "textDocument/" .. target }) > 0 then
      vim.lsp.buf[target]()
    else
      vim.cmd.normal({ args = { key }, bang = true })
    end
  end, { desc = "Go to " .. target })
end
map("n", "<leader>w", "<Cmd>write<CR>", { desc = "Save file" })
map(nx, "x", "<Esc><Cmd>quit<CR>")
map(nx, "J", "<Esc><Cmd>tabprevious<CR>")
map(nx, "K", "<Esc><Cmd>tabnext<CR>")
map(nx, "H", "<Esc><C-o>")
map(nx, "L", "<Esc><C-i>")

local closed = {}
vim.api.nvim_create_autocmd("BufWinLeave", {
  group = vim.api.nvim_create_augroup("ReopenFile", { clear = true }),
  callback = function(event)
    if vim.bo[event.buf].buftype == "" and vim.bo[event.buf].buflisted and event.file ~= "" then
      table.insert(closed, vim.api.nvim_buf_get_name(event.buf))
    end
  end,
})
map(nx, "X", function()
  while #closed > 0 do
    local path = table.remove(closed)
    if vim.fn.filereadable(path) == 1 and #vim.fn.win_findbuf(vim.fn.bufnr(path)) == 0 then
      vim.cmd.tabedit(vim.fn.fnameescape(path))
      return
    end
  end
  vim.notify("No recently closed file")
end, { desc = "Reopen last closed file" })

local config = vim.fn.stdpath("config")
map("n", "<leader>rc", function() vim.cmd.tabedit(config .. "/init.lua") end)
map("n", "<leader>lz", function() vim.cmd.tabedit(config .. "/lua/config/lazy.lua") end)
map("n", "<leader>rl", function() vim.cmd.source(config .. "/init.lua") end, { desc = "Reload config" })
