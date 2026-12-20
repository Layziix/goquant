#!/bin/sh
# Opens the test coverage of the library in the browser, then removes the profile.
# Works on Linux and in WSL, where the page opens in the Windows browser.
# disclaimer: I AI generated it (not part of this project intent)
set -e
cd "$(dirname "$0")/.."

page="${TMPDIR:-/tmp}/goquant-coverage.html" # kept: the browser may load it after the script ends
trap 'rm -f coverage.out' EXIT

go test -coverpkg=./circuit/...,./internal/...,./sim/... -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o "$page"

if command -v wslpath >/dev/null; then
    windows_page=$(wslpath -w "$page")
    if ls /proc/sys/fs/binfmt_misc/WSLInterop* >/dev/null 2>&1; then
        explorer.exe "$windows_page" || true # explorer.exe exits with 1 even when it works
    else
        # WSL cannot start Windows programs (interop disabled): open the page by hand
        printf 'Open this in your browser: %s\n' "$windows_page" # printf: echo would mangle the backslashes
    fi
elif command -v xdg-open >/dev/null; then
    xdg-open "$page"
else
    echo "Open $page in your browser."
fi
