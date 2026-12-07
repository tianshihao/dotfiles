# VSCodeVim compatibility

Baseline: VSCodeVim 1.33.1 on omen4pro. These settings preserve the existing
Chinese word motions and distinguish standalone Neovim (including GUIs) from
VS Code with the VSCode Neovim extension.

| Feature | Neovim behavior |
| --- | --- |
| Multi-cursor | In standalone Neovim, `gb` or Ctrl+D selects the current word, then adds the next selection on each press. From Visual mode it starts from the selection. Ctrl+Alt+Up/Down adds an adjacent cursor; Escape leaves Visual first, then clears the cursors. `<leader><C-d>` is the old half-page scroll. In VS Code, `gb` starts the host's multi-selection; use VS Code's Ctrl+D once the extension hands editing back to the host. |
| Surround and Sneak | Normal `ys{motion}`, `ds`, `cs`; Visual `S` and `gS`. Normal `s/S` and operator-pending `z/Z` use Sneak; Visual `s` remains native Vim. Existing Chinese-aware motion and EasyMotion keys are unchanged. Surround tag prompts and language-specific edge cases vary. |
| Commentary | Native `gcc`, `gc{motion}`, Visual `gc`; Comment.nvim supplies `gC{motion}` and Visual `gC`. Comment delimiters depend on the filetype. |
| Text objects | `ii/ai/aI` for indentation, `ie/ae` for the buffer, `ia/aa` for arguments. `af` expands a characterwise selection through enclosing quotes, brackets, braces or tags; this is not a language parser. |
| Subword motions | `<leader>mw/mb/me` and `i<leader>w`. Keep Save and other existing leader mappings instead of taking over their keys. |
| Replace with register | `<leader>R{motion}`, `<leader>RR`, or Visual `<leader>R`. Use Ctrl+K as the register prefix in Normal or Visual mode; native `"` and Insert-mode bindings are unchanged. For VS Code, merge the two entries from [vscode-register-keybindings.json](vscode-register-keybindings.json) into your User Keyboard Shortcuts (JSON). They take priority over Ctrl+K chords in those editor modes, only for the active Vim extension. `gr` is reserved for references; Neovim LSP `gr*` defaults remain accessible under `<leader>l*`. |
| Search and navigation | Visual `*` and `#` are literal selection searches. `gi` jumps to definition, `gd` (also `gD`) to declaration, and `gr` finds references, matching the VSCodeVim remaps on omen4pro. Standalone uses the corresponding LSP requests; available results depend on the provider and index. `gh` shows hover information. Native `gq` formats text. |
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
