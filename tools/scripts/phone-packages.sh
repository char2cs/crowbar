#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../../app"

own=()
for manifest in mobile/crates/*/Cargo.toml; do
  own+=(-p "$(basename "$(dirname "$manifest")")")
done
cargo tree --locked "${own[@]}" --target aarch64-apple-ios --edges normal --prefix none --format '{p}' |
  sed -n 's/^\([^ ]*\) v.* (\/.*/-p \1/p' | LC_ALL=C sort -u
