# Working with dotfiles

## Bootstrap

- Run from the checkout root containing `go.mod` and `dotfiles.yaml`. Edit the repository first. Rebuild if the binary is missing or the Go sources have changed.
- macOS / Linux: `sh ./setup.sh --check-only` inspects the toolchain. Run `sh ./setup.sh` to build `./dotctl`.
- Windows PowerShell: `.\setup.ps1 -CheckOnly` inspects the toolchain. Run `.\setup.ps1` to build `.\dotctl.exe`. Substitute that path in the commands below.
- Setup prefers an installed Go 1.25+. Otherwise it verifies an [official Go archive](https://go.dev/dl/) against [the pinned SHA-256 hashes](tools/go-toolchain.txt) before extracting into a private user cache. No global install or permanent PATH edit. On Unix use curl or wget, tar, and sha256sum or shasum.
- Set `DOTCTL_CACHE` to an absolute directory to override the toolchain cache. Offline builds need the matching archive there under its original name or an installed toolchain, plus cached Go modules. Setup does not deploy user files.

## Non-interactive commands

Use `--json` for a single JSON object on stdout with `command`, `ok`, `exitCode` and an `error` string on failure. No prompts or TUI. Parse the response even on nonzero exits. This is a local subprocess interface.

1. List enabled apps and resolved host paths with `./dotctl status --json`. Status may succeed while individual apps are blocked. Confirm that the selected target belongs to the intended host.
2. Run `./dotctl plan APP --json`. Review `id`, `source`, `target`, `changes`, `pending` and `blocked`. Treat deletes and local changes carefully. Use `./dotctl diff APP PATH --json` for specific files. Paths are relative to the app source. Diff may contain private data.
3. Resolve only when the intended whole-file version is clear. Use `./dotctl resolve APP PATH --keep --plan ID --json` to retain the local version or swap `--keep` for `--repo` to choose the repository. This stages a choice. Plan again after **each** decision. Preserve unrelated edits and merge manually when both versions matter.
4. For a requested deployment, when unblocked and pending, use `./dotctl apply APP --plan ID --json` with the reviewed ID. Never bypass conflicts by copying entire directories.
5. Run `./dotctl verify APP --json` and re-plan. Report exceptions, failures and anything still pending. Git commits and pushes are separate actions.

`./dotctl check APP --json` is an optional source diagnostic. For Neovim it runs trusted Lua in a temporary config directory using installed plugins. A normal `nvim` startup after sync lets lazy.nvim install missing plugins. Apply and verify only check files.

Exit 0 means success. Exit 1 is an error. Exit 2 indicates conflicts and a blocked plan still includes the review ID. Exit 3 means the review is stale. Inspect a fresh preview before retrying.

## Capture and recovery

- Only when requested, preview a single local file with `./dotctl capture APP PATH --json`. Review the diff and pass that preview's `id` to `./dotctl capture APP PATH --write ID --json` to write to the repository.
- `./dotctl rollback APP --json` previews the last batch, including staged decisions. Confirm `batch` and `paths` before using `./dotctl rollback APP --token TOKEN --json` with the returned `token`. Later local changes can block rollback.
- Keep `~/.dotctl` private. Backups contain file contents. Keep secrets, histories, generated binaries and installation trees out of the manifest. `DOTCTL_CONFIG` selects the YAML file and `DOTCTL_HOME` selects the state root.

## Development

Use `go test -trimpath ./...` and `go vet -trimpath ./...`. For write tests use isolated temporary directories with `DOTCTL_HOME`, `DOTCTL_CONFIG` and `DOTCTL_TARGET_<APP>` overrides. With Go installed, `go run ./cmd/clean --dry-run` lists known repository build outputs. Omit `--dry-run` only for requested cleanup. Keep the shared Go cache and all sync state intact.
