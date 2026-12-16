# dotctl

Sync [dotfiles.yaml](dotfiles.yaml) on macOS, Linux and Windows. Run from the repository root.

| Task | macOS / Linux | Windows PowerShell |
|---|---|---|
| **1. Build or update** | `sh ./setup.sh` | `.\setup.ps1` |
| **2. Open the TUI** | `./dotctl` | `.\dotctl.exe` |
| Preview cleanup | `sh ./setup.sh --clean --dry-run` | `.\setup.ps1 -Clean -DryRun` |
| Remove local builds, including the executable | `sh ./setup.sh --clean` | `.\setup.ps1 -Clean` |

Setup uses Go 1.25+ or downloads a [verified toolchain](tools/go-toolchain.txt) into your user cache.
It builds `./dotctl` or `.\dotctl.exe` beside `go.mod`. No admin access needed.

<details>
<summary>Manual build with Go 1.25+</summary>

| macOS / Linux | Windows PowerShell |
|---|---|
| `env CGO_ENABLED=0 go build -trimpath -o ./dotctl ./cmd/dotctl` | `$env:CGO_ENABLED="0"; go build -trimpath -o .\dotctl.exe ./cmd/dotctl` |

Run `go run ./cmd/clean` to remove local build outputs. Git ignores the executables.

</details>

**TUI** · `j/k` move · `h/l` back/open · `d` diff · `K` keep local · `o` use repo · `a` review · `y` apply · `q` quit

## CLI

On Windows, use `.\dotctl.exe` in place of `./dotctl`.

```sh
./dotctl status
./dotctl plan nvim
./dotctl diff nvim init.lua
./dotctl apply nvim
./dotctl verify nvim
```

Start `nvim` after syncing so lazy.nvim can install missing plugins.
If an existing installation still shows the previous Markdown rendering,
run `:Lazy update render-markdown-dotfiles.nvim` in the same Neovim profile
and then restart Neovim (in VS Code, run **Developer: Reload Window**).
This updates only the render-markdown fork to the configured revision;
`dotctl verify nvim` checks configuration files, not plugin checkouts.
`./dotctl check nvim` is an optional startup test using installed plugins. Sync and verify work without Neovim.

## AI and scripts

```sh
./dotctl plan nvim --json
./dotctl apply nvim --plan REVIEWED_ID --json
./dotctl verify nvim --json
```

Replace `REVIEWED_ID` with the plan's `id` only after reviewing changes and resolving conflicts.
Use `./dotctl --help` or see [AGENTS.md](AGENTS.md) for non-interactive conflict resolution, capture and rollback.
