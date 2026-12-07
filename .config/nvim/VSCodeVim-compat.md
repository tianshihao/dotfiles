# VSCodeVim compatibility

Baseline: VSCodeVim 1.33.1 on omen4pro. These settings preserve the existing
Chinese word motions and distinguish standalone Neovim (including GUIs) from
VS Code with the VSCode Neovim extension.

| Feature | Neovim behavior |
| --- | --- |
| Multi-cursor | In standalone Neovim, `gb` selects the current word, then adds the next match on each press. From Visual mode it starts from the selection. Escape leaves Visual first, then clears the cursors. In VS Code, `gb` starts the host multi-selection. Ctrl+D is not remapped for multi-cursor; in standalone Neovim Normal/Visual mode it scrolls down half a page. |
| Surround and Sneak | Normal `ys{motion}`, `ds`, `cs`; Visual `S` and `gS`. Normal `s/S` and operator-pending `z/Z` use Sneak; Visual `s` remains native Vim. Existing Chinese-aware motion and EasyMotion keys are unchanged. Surround tag prompts and language-specific edge cases vary. |
| Commentary | Native `gcc`, `gc{motion}`, Visual `gc`; Comment.nvim supplies `gC{motion}` and Visual `gC`. Comment delimiters depend on the filetype. |
| Text objects | `ii/ai/aI` for indentation, `ie/ae` for the buffer, `ia/aa` for arguments. |
| Subword motions | `<leader>mw/mb/me` and `i<leader>w`. Keep Save and other existing leader mappings instead of taking over their keys. |
| Replace with register | `<leader>R{motion}`, `<leader>RR`, or Visual `<leader>R`. Use Ctrl+L as the register prefix in Normal or Visual mode. VS Code with VSCode Neovim forwards Ctrl+L by default; no User Keyboard Shortcuts entry is needed. Normal-mode redraw moves to <leader><C-l>. Native register syntax and Insert bindings remain unchanged. The separate VSCodeVim extension does not load this Lua configuration. |
| Navigation | `gi` jumps to definition, `gd` to declaration, and `gr` finds references, matching the VSCodeVim remaps on omen4pro. Standalone uses the corresponding LSP requests; available results depend on the provider and index. Neovim keeps its built-in `gr`-prefixed LSP mappings, so `gr` waits for the mapping timeout. Native `gq` formats text. |
| Feedback and input | Relative numbers, yank highlight, clipboard, and IME switching keep the existing Neovim setup. VSCodeVim's optional status-bar color control and mark signs are off in the baseline. |

VS Code workbench features, mouse gestures, key-dispatch rules, extension commands,
and VSCodeVim's settings and experimental .vimrc importer are not reproduced in
standalone Neovim. Native Neovim editing/Ex commands also are not a clone of
VSCodeVim's implementation. The embedded extension uses VS Code's selections,
so multi-cursor Normal mode and per-cursor registers are not identical there.
Do not enable both Vim extensions for the same VS Code editor.

Regression test (standalone, uses scratch buffers; use this config as the active Neovim config):

```sh
nvim --headless -n -i NONE -c 'luafile tests/nvim_vscodevim.lua'
```
