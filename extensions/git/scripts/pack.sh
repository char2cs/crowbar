#!/usr/bin/env bash
set -euo pipefail

manifest_name=crowbar.extension.yaml
package_suffix=crowbar-ext

usage() {
  echo "usage: pack.sh <manifest> <stage-dir> <out-dir>"
  exit 2
}

fail() {
  echo "pack: $*" >&2
  exit 1
}

digest() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | cut -d' ' -f1
    return
  fi
  shasum -a 256 "$1" | cut -d' ' -f1
}

manifest_value() {
  sed -n "s/^$2:[[:space:]]*\([^[:space:]#]*\).*/\1/p" "$1" | head -n 1
}

files_block() {
  local stage=$1 path
  printf 'files:\n'
  while IFS= read -r path; do
    printf '  %s: %s\n' "$path" "$(digest "$stage/$path")"
  done < <(cd "$stage" && find . -type f ! -name "$manifest_name" | sed 's|^\./||' | LC_ALL=C sort)
}

write_manifest() {
  local source=$1 stage=$2 block
  block=$(mktemp)
  files_block "$stage" >"$block"
  awk -v block="$block" '
    /^files:/ {
      skipping = 1
      placed = 1
      while ((getline line < block) > 0) print line
      next
    }
    skipping && /^[[:space:]]/ { next }
    { skipping = 0; print }
    END {
      if (placed) exit
      while ((getline line < block) > 0) print line
    }
  ' "$source" >"$stage/$manifest_name"
  rm -f "$block"
}

zip_stage() {
  python3 -I - "$1" "$2" <<'PY'
import os
import sys
import zipfile

stage, target = sys.argv[1], sys.argv[2]
names = sorted(
    os.path.relpath(os.path.join(root, name), stage)
    for root, _, files in os.walk(stage)
    for name in files
)
with zipfile.ZipFile(target, "w", zipfile.ZIP_DEFLATED) as archive:
    for name in names:
        info = zipfile.ZipInfo(name, (1980, 1, 1, 0, 0, 0))
        info.external_attr = 0o644 << 16
        info.compress_type = zipfile.ZIP_DEFLATED
        with open(os.path.join(stage, name), "rb") as handle:
            archive.writestr(info, handle.read())
PY
}

publish() {
  local scripts=$1 id=$2 version=$3 package=$4 sha
  sha=$(digest "$package")
  if "$scripts/artifact.sh" resolve extension "$id" "$version" "$sha" >/dev/null 2>&1; then
    echo "$sha"
    return
  fi
  "$scripts/artifact.sh" publish extension "$id" "$version" "$package"
}

main() {
  [[ $# -eq 3 ]] || usage
  local manifest=$1 stage=$2 out=$3
  [[ -f "$manifest" ]] || fail "missing manifest: $manifest"
  [[ -d "$stage" ]] || fail "missing stage: $stage"

  local id version scripts package
  id=$(manifest_value "$manifest" id)
  version=$(manifest_value "$manifest" version)
  [[ -n "$id" && -n "$version" ]] || fail "manifest has no id or version: $manifest"
  scripts=$(cd "$(dirname "$0")/../../../tools/scripts" && pwd)

  write_manifest "$manifest" "$stage"
  mkdir -p "$out"
  package="$out/$id-$version.$package_suffix"
  rm -f "$package"
  zip_stage "$stage" "$package"
  publish "$scripts" "$id" "$version" "$package"
}

main "$@"
