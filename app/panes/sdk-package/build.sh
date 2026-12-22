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

cp -r "$panes"/src/sdk/. "$stage"
cp "$panes/src/sdk/pane-sdk.ts" "$stage/index.ts"
cp "$here/package.json" "$here/tsconfig.json" "$stage"
(cd "$panes" && bunx tsc -p "$stage/tsconfig.json")
(cd "$stage" && npm pack --silent --pack-destination "$stage" >/dev/null)

tarball="$stage/crowbar-pane-sdk-$version.tgz"
sha=$(sha256sum "$tarball" | cut -d' ' -f1)
if "$scripts/artifact.sh" resolve pane-sdk pane-sdk "$version" "$sha" >/dev/null 2>&1; then
  echo "$sha"
  exit 0
fi
"$scripts/artifact.sh" publish pane-sdk pane-sdk "$version" "$tarball"
