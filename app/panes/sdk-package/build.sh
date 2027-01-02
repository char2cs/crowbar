#!/usr/bin/env bash
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
panes=$(cd "$here/.." && pwd)
scripts=$(cd "$panes/../../tools/scripts" && pwd)

version=$(node -p "require('$here/package.json').version")
sdk_version=$(sed -n "s/^export const SDK_VERSION = '\(.*\)'$/\1/p" "$panes/src/sdk/sdk-limits.ts")
if [[ "$version" != "$sdk_version.0" ]]; then
  echo "pane-sdk: package version $version does not match SDK_VERSION $sdk_version" >&2
  exit 1
fi

stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT

digest() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | cut -d' ' -f1
    return
  fi
  shasum -a 256 "$1" | cut -d' ' -f1
}

store() {
  node -e '
    const fs = require("fs")
    const zlib = require("zlib")
    const file = process.argv[1]
    const tar = zlib.gunzipSync(fs.readFileSync(file))
    const size = 65535
    const parts = [Buffer.from([31, 139, 8, 0, 0, 0, 0, 0, 0, 255])]
    for (let at = 0; at < tar.length; at += size) {
      const block = tar.subarray(at, at + size)
      const head = Buffer.alloc(5)
      head[0] = at + size < tar.length ? 0 : 1
      head.writeUInt16LE(block.length, 1)
      head.writeUInt16LE(block.length ^ size, 3)
      parts.push(head, block)
    }
    const tail = Buffer.alloc(8)
    tail.writeUInt32LE(zlib.crc32(tar), 0)
    tail.writeUInt32LE(tar.length, 4)
    fs.writeFileSync(file, Buffer.concat([...parts, tail]))
  ' "$1"
}

cp -r "$panes"/src/sdk/. "$stage"
cp "$panes/src/sdk/pane-sdk.ts" "$stage/index.ts"
cp "$here/package.json" "$here/tsconfig.json" "$stage"
(cd "$panes" && bunx tsc -p "$stage/tsconfig.json")

geist="$panes/node_modules/@fontsource-variable/geist-mono"
instrument="$panes/node_modules/@fontsource/instrument-serif"
licenses="$panes/../../legal/licenses"
mkdir -p "$stage/dist/fonts" "$stage/dist/licenses"
cp "$panes/public/fonts/CalSansUI.woff2" "$geist"/files/*.woff2 "$instrument"/files/*-latin{,-ext}-400-*.woff2 "$stage/dist/fonts/"
cp "$licenses/CalSans-OFL-1.1.txt" "$licenses/Geist-OFL-1.1.txt" "$licenses/InstrumentSerif-OFL-1.1.txt" "$stage/dist/licenses/"
cp "$here/fonts.css" "$stage/dist/fonts.css"
sed -e '/^\/\*/d' -e "s/'Geist Mono Variable'/'Geist Mono'/" -e 's#\./files/#./fonts/#' \
  "$geist/index.css" "$geist/wght-italic.css" | awk 1 >>"$stage/dist/fonts.css"
sed -e '/^\/\*/d' -e 's#, url([^)]*\.woff) [^;]*##' -e 's#\./files/#./fonts/#' \
  "$instrument"/latin{,-ext}-400{,-italic}.css | awk 1 >>"$stage/dist/fonts.css"
chmod -R u=rwX,go=rX "$stage"
(cd "$stage" && npm pack --silent --pack-destination "$stage" >/dev/null)

tarball="$stage/crowbar-pane-sdk-$version.tgz"
store "$tarball"
sha=$(digest "$tarball")
if "$scripts/artifact.sh" resolve pane-sdk pane-sdk "$version" "$sha" >/dev/null 2>&1; then
  echo "$sha"
  exit 0
fi
"$scripts/artifact.sh" publish pane-sdk pane-sdk "$version" "$tarball"
