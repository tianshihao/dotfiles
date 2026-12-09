# VSCodeVim README compatibility

Reference: [VSCodeVim README](https://github.com/VSCodeVim/Vim#readme). This
checklist distinguishes standalone Neovim from VS Code running the **VSCode
Neovim** extension. It does not install or reconfigure the separate VSCodeVim
extension; do not enable both in the same editor.

| README feature | Behavior in this config |
| --- | --- |
| Multi-cursor | In standalone Neovim, `gb` selects the word or adds the next match, including from Visual. `:AddCursorAbove` / `:AddCursorBelow` add an adjacent cursor without any new shortcut. Each cursor can yank and paste its own text. Escape from multi-cursor Visual enters multi-cursor Normal; Escape again clears the cursors. In VS Code, `gb` uses host selections and Add Cursor Above/Below is available through the Command Palette. Host multi-cursor editing does not reproduce standalone per-cursor registers or its two-stage Escape. Normal/Visual `Ctrl+D` is not rebound for multi-cursor; stock VSCodeVim documents a different platform shortcut. |
| vim-airline | Native mode display; the optional VS Code status-bar color overrides are not enabled or copied. |
| EasyMotion | Existing EasyMotion search, forward/backward jumps, two-character variants and bidirectional jumps remain enabled, including Chinese-aware search. Marker colors, ordering and matching are those of the Neovim plugin; this is not a copy of the VS Code decoration settings. |
| Surround | Normal `ys{motion}`, `ds`, `cs`; Visual `S` (`gS` retained). For tags, `t` or `<` starts tag entry. Complete a tag with `>`; when renaming an existing tag, Enter with just the new name preserves ordinary existing attributes. Example: `cs"t123>` turns a quoted word into a tag; `csttem<CR>` changes the enclosing tag to `em`. The implementation uses Vim tag objects, not a full HTML parser. |
| Commentary | `gcc`, `gc{motion}`, Visual `gc`, `gC{motion}` and Visual `gC`; uses Neovim filetype comment rules, not the host VS Code rules. |
| Indent objects | `ii`, `ai`, `aI`; respectively the block, block plus preceding line, or block plus preceding and following line. |
| Sneak | Normal `s/S`, operator-pending `z/Z`, two-character search; Visual `s` is still native. Existing Chinese-aware motion and repeat behavior is kept. |
| CamelCaseMotion | Existing `<leader>mw`, `<leader>mb`, `<leader>me` and `i<leader>w` via the CJK plugin when its CamelCase module is present. No overwrite of existing Save or other leader bindings to match the upstream defaults. |
| Input Method | Existing `im-select.nvim` setup remains in place; no change to the selected system input source or its IDs. |
| ReplaceWithRegister | Explicitly excluded from this alignment. The former `<leader>R` substitute mappings have been removed; the `Ctrl+L` register prefix and `gr` navigation remain untouched. |
| Entire-buffer objects | `ae` includes the full buffer; `ie` excludes leading and trailing blank lines. |
| Argument objects | `ia` / `aa` omit/include a separator as appropriate. Argument lists use `()` or `[]` and commas by default, with nesting and quoting handled by mini.ai's matching rules. The VSCodeVim JSON configuration for custom argument delimiters is not imported. |
| README navigation tricks | Visual `af` grows across enclosing quotes, brackets, or tags; Visual `gq` preserves comment leaders when wrapping; `gh` shows hover information in both editors. `gi` (definition), `gd` (declaration), and `gr` (references) intentionally follow the existing personal VSCodeVim remaps, not the upstream `gd` default. The built-in Neovim `gr`-prefixed LSP mappings are unchanged. |

Neovim uses its own Vim modes, options, commands and key mappings. The README's
VS Code extension installation, JSON options/remap schema, key dispatch,
workbench and Quick Pick behavior and `.vimrc` import switch are host features,
not copied into this configuration. Existing clipboard, CJK motions, Windows
and Mac input methods, `<leader>` and other confirmed keys are kept.

Regression (standalone, using this as the active Neovim config; run from `.config/nvim`):

```sh
nvim --headless -n -i NONE -c 'luafile tests/nvim_vscodevim.lua'
```
