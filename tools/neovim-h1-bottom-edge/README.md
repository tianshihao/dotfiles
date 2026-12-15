# Markdown H1 bottom edge: frontend prototypes

Superseded: the active native Markdown configuration does not draw an H1
underline. These historical experiments are not used by dotctl or Lazy.

These source patches are opt-in and are not applied by dotctl. The
existing binaries, Neovim configuration and Markdown files are unchanged.

| Frontend | Upstream revision | Patch |
| --- | --- | --- |
| [Neovide](https://github.com/neovide/neovide) | `e91965a4a9de92a3e95eb776b191ef9cccb071b4` | `neovide-h1-bottom.patch` |
| [Neovim Qt](https://github.com/equalsraf/neovim-qt) | `c8f98f1b31b1e051cab36c648318a904bf65a70f` | `neovim-qt-h1-bottom.patch` |

In a separate checkout of the listed upstream revision, run
`git apply --check <absolute-path-to-patch>`, then `git apply <absolute-path-to-patch>`.
Build using the upstream instructions. No change is needed to the
dotfiles renderer: it already publishes the `RenderMarkdownH1Border`
highlight. The patched frontends use the named highlight metadata to
draw a strip at the cell's bottom instead of a font underline, without
adding a buffer or display row. Normal underlines keep their existing
path.

Verified on omen4pro: both patches reverse-apply against the patched
checkouts, and an embedded Neovim RPC test distinguishes the H1 marker
inside a combined highlight from an ordinary underline. Full builds
and GUI comparisons were not verified at publication.

Terminal Neovim is not fixed by either patch. The terminal emulator
controls the pixel position of SGR underline. A pixel-exact TUI solution
would need a terminal-specific rendering change; no TUI behavior or
terminal profile is changed here.
