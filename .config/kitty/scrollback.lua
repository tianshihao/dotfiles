local top, row, column = ...
local api = vim.api

vim.cmd([[
  set laststatus=0 cmdheight=0 noruler noshowmode noshowcmd
  set guicursor=a:hor15
  setlocal nonumber norelativenumber nocursorline scrolloff=0 sidescrolloff=0 virtualedit=onemore
  highlight Normal guifg=NONE guibg=NONE ctermfg=NONE ctermbg=NONE
]])

-- Kitty already split soft wraps into physical rows. Avoid an extra final LF.
local lines = api.nvim_buf_get_lines(0, 0, -1, false)
api.nvim_buf_set_lines(0, 0, -1, false, {})
-- Let Kitty render indexed ANSI colors using its own palette.
for index = 0, 15 do
  vim.b['terminal_color_' .. index] = ''
end
local channel = api.nvim_open_term(0, {})
vim.bo.scrollback = math.max(1, #lines)
vim.bo.readonly = true
vim.bo.swapfile = false

-- The terminal updates its buffer asynchronously, including the scrollback.
local ready = false
api.nvim_buf_attach(0, false, {
  on_lines = function()
    ready = true
    return true
  end,
})
api.nvim_chan_send(channel, table.concat(lines, '\n'))
vim.wait(200, function() return ready end, 2)

local last = api.nvim_buf_line_count(0)
top = math.max(1, math.min(top, last))
local cursor = row == 0 and top or last - api.nvim_win_get_height(0) + row
api.nvim_win_set_cursor(0, { math.max(top, math.min(cursor, last)), 0 })
vim.cmd('normal! ' .. math.max(1, math.min(column, vim.o.columns)) .. '|')
vim.fn.winrestview({ topline = top, leftcol = 0 })

for _, key in ipairs({ 'i', 'I', 'a', 'A' }) do
  vim.keymap.set('n', key, '<Nop>', { buffer = true })
end
api.nvim_create_autocmd('TermEnter', { buffer = 0, command = 'stopinsert' })
vim.keymap.set('n', 'q', '<Cmd>quit!<CR>', { buffer = true })
