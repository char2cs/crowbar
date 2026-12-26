#!/usr/bin/env bash
# Prints the api/ packages that are not the same program on macOS as on Linux:
# other files compile there, or the code asks which system it is on.
set -euo pipefail
cd "$(dirname "$0")/../../api"

files() {
  CGO_ENABLED=1 GOOS=$1 GOARCH=$2 go list -e -tags noEmbed -f \
    '{{$p := .ImportPath}}{{range .GoFiles}}{{$p}} {{.}}{{"\n"}}{{end}}{{range .CgoFiles}}{{$p}} {{.}}{{"\n"}}{{end}}{{range .TestGoFiles}}{{$p}} {{.}}{{"\n"}}{{end}}{{range .XTestGoFiles}}{{$p}} {{.}}{{"\n"}}{{end}}' \
    ./... | sed '/^$/d' | LC_ALL=C sort -u
}

asks_the_system() {
  grep -rl --include='*.go' 'runtime\.GOOS' . | xargs -n1 dirname | LC_ALL=C sort -u |
    CGO_ENABLED=1 GOOS=darwin GOARCH=arm64 xargs go list -e -tags noEmbed -f '{{if .GoFiles}}{{.ImportPath}}{{else if .TestGoFiles}}{{.ImportPath}}{{else if .XTestGoFiles}}{{.ImportPath}}{{end}}'
}

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
files linux amd64 >"$work/linux"
files darwin arm64 >"$work/darwin"
{
  LC_ALL=C comm -13 "$work/linux" "$work/darwin" | cut -d' ' -f1
  asks_the_system
} | sed '/^$/d' | LC_ALL=C sort -u
