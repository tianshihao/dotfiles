-- Firenvim replaces browser textareas with a real Neovim instance, so the
-- browser frame needs a compact UI instead of the terminal one.
local function browser_ui()
  vim.o.laststatus = 0
  vim.o.showtabline = 0
  vim.o.number = false
  vim.o.relativenumber = false
  vim.o.guifont = "Sarasa Term SC:h16"
end

return {
  "glacambre/firenvim",
  build = ":call firenvim#install(0)",
  lazy = false,
  init = function()
    vim.g.firenvim_config = {
      globalSettings = { cmdlineTimeout = 3000 },
      localSettings = {
        [".*"] = {
          takeover = "always",
          selector = 'textarea:not([readonly], [aria-readonly]), div[role="textbox"]',
        },
      },
    }
    if vim.g.started_by_firenvim then
      browser_ui()
    end
  end,
  config = function()
    if not vim.g.started_by_firenvim then
      return
    end
    local group = vim.api.nvim_create_augroup("FirenvimSync", { clear = true })
    vim.api.nvim_create_autocmd({ "TextChanged", "TextChangedI" }, {
      group = group,
      nested = true,
      command = "silent write",
    })
    vim.api.nvim_create_autocmd("BufEnter", {
      group = group,
      pattern = "github.com_*.txt",
      command = "set filetype=markdown",
    })
  end,
}