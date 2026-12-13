#!/bin/sh
# Build dotctl in this checkout. Toolchain downloads are private to this user.
set -eu

die() {
    printf 'setup: %s\n' "$*" >&2
    exit 1
}

clean=no
case "$#:${1:-}" in
    0:) check=no ;;
    1:--check-only) check=yes ;;
    1:--clean) check=no; clean=yes ;;
    2:--clean) [ "$2" = --dry-run ] || die 'Use --clean --dry-run'; check=no; clean=preview ;;
    1:-h|1:--help) printf 'Usage: sh setup.sh [--check-only | --clean [--dry-run]]\n'; exit 0 ;;
    *) die 'Usage: sh setup.sh [--check-only | --clean [--dry-run]]' ;;
esac

CDPATH=''
cd -P "$(dirname "$0")" || die 'Cannot enter the checkout.'
[ -f go.mod ] && [ -f cmd/dotctl/main.go ] || die 'Missing dotctl source files.'

case "$(uname -s)" in
    Darwin) os=darwin ;;
    Linux) os=linux ;;
    *) die 'Supported hosts: macOS and Linux. Use setup.ps1 on Windows.' ;;
esac
case "$(uname -m)" in
    arm64|aarch64) arch=arm64 ;;
    amd64|x86_64) arch=amd64 ;;
    *) die 'Supported architectures: amd64 and arm64.' ;;
esac

# Do not let even "go version" download a toolchain in check-only mode.
export GOTOOLCHAIN=local GOWORK=off
usable_go() {
    "$1" version 2>/dev/null | awk '
        $3 ~ /^go[0-9]+\.[0-9]+(\.[0-9]+)?$/ {
            split(substr($3,3), v, /\./)
            ok = v[1]+0 > 1 || (v[1]+0 == 1 && v[2]+0 >= 25)
        }
        END { exit !ok }'
}

sha256() {
    if command -v sha256sum >/dev/null 2>&1; then
        sha256sum < "$1"
    elif command -v shasum >/dev/null 2>&1; then
        shasum -a 256 < "$1"
    else
        die 'Install sha256sum or shasum.'
    fi
}

prepare_go() {
    [ -f tools/go-toolchain.txt ] || die 'Missing tools/go-toolchain.txt.'
    entry=$(awk -v host="$os-$arch" '
        {sub(/\r$/, "")}
        NF == 2 && $2 ~ ("^go[0-9]+[.][0-9]+[.][0-9]+[.]" host "[.]tar[.]gz$") &&
            length($1) == 64 && $1 ~ /^[0-9a-fA-F]+$/ { print tolower($1), $2; n++ }
        END { if (n != 1) exit 1 }
    ' tools/go-toolchain.txt) || die "Expected one pinned toolchain for $os-$arch."
    expected=${entry%% *}
    filename=${entry#* }
    cache=${DOTCTL_CACHE:-${XDG_CACHE_HOME:-$HOME/.cache}/dotctl}
    case "$cache" in /*) ;; *) die 'The toolchain cache must be an absolute path.' ;; esac
    archive=$cache/$filename
    dest=$cache/${filename%.tar.gz}
    go=$dest/bin/go
    unset GOROOT
    if [ -x "$go" ] && usable_go "$go"; then
        return
    fi
    [ ! -e "$dest" ] || die "Invalid cached toolchain at $dest."
    url=https://go.dev/dl/$filename
    if [ -f "$archive" ]; then
        printf 'Using local archive %s\n' "$archive"
    else
        printf 'Toolchain download: %s\n' "$url"
    fi
    [ "$check" = no ] || return 0

    mkdir -p "$cache"
    tmp=$(mktemp -d "$cache/.dotctl-setup.XXXXXXXX")
    trap 'rm -rf "$tmp"' 0
    trap 'exit 1' HUP INT TERM
    if [ -f "$archive" ]; then
        cp "$archive" "$tmp/go.tar.gz"
    elif command -v curl >/dev/null 2>&1; then
        curl -fLsS --retry 3 --proto '=https' "$url" -o "$tmp/go.tar.gz"
    elif command -v wget >/dev/null 2>&1; then
        wget -O "$tmp/go.tar.gz" "$url"
    else
        die "Install curl or wget, or place the official archive at $archive."
    fi

    actual=$(sha256 "$tmp/go.tar.gz")
    [ "${actual%% *}" = "$expected" ] || die "SHA-256 mismatch for $filename."
    tar -xzf "$tmp/go.tar.gz" -C "$tmp"
    usable_go "$tmp/go/bin/go" || die 'The downloaded Go toolchain does not run on this system.'
    [ ! -e "$dest" ] || die 'Another setup created this toolchain. Run setup again.'
    mv "$tmp/go" "$dest"
}

go=$(command -v go || true)
if [ -z "$go" ] || ! usable_go "$go"; then
    prepare_go
fi
printf 'Go: %s\nTarget: %s/dotctl (%s/%s)\n' "$go" "$PWD" "$os" "$arch"
[ "$check" = no ] || exit 0
export CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" GOAMD64=v1
if [ "$clean" != no ]; then
    set --
    if [ "$clean" = preview ]; then set -- --dry-run; fi
    "$go" run ./cmd/clean "$@"
    exit 0
fi
[ ! -d ./dotctl ] && [ ! -L ./dotctl ] || die 'Refusing to replace a directory or symlink at ./dotctl.'
"$go" build -trimpath -o ./dotctl ./cmd/dotctl
printf 'Built %s/dotctl. Run ./dotctl from the repository root.\n' "$PWD"
