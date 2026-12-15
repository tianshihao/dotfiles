# Neovim Markdown / Telekasten rendering

The source of truth for the personal render-markdown profile is
[tianshihao/render-markdown.nvim, branch dotfiles](https://github.com/tianshihao/render-markdown.nvim/tree/dotfiles).
This repository configures its source and pinned revision in
lua/config/lazy.lua and lazy-lock.json. Use the fork for edits to heading
numbering, theme, native Markdown options or VS Code decorations.

The three native frontends share heading fill and section numbering without
a first-level underline. VS Code retains its existing H1 border and
aligned heading, code and quote bands. Markdown fence examples stay literal.

After dotctl applies the Neovim files, a fresh nvim startup installs the
fork through Lazy. The fork has its own Lazy name so an old upstream cache
cannot mask the change on another machine. Do not edit the plugin cache.
See tests/dotfiles in the fork for the native, VS Code, theme and layout checks.
The older standalone frontend patch experiment is not part of this setup.
