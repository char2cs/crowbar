#!/usr/bin/env bash
set -euo pipefail

kinds="wit extkit pane-sdk extension"
meta_name=artifact.meta

usage() {
  echo "usage: artifact.sh publish <kind> <name> <version> <file>"
  echo "       artifact.sh resolve <kind> <name> <version> [sha256]"
  echo "kinds: $kinds"
  exit 2
}

fail() {
  echo "artifact: $*" >&2
  exit 1
}

root() {
  if [[ -n "${ARTIFACT_DIR:-}" ]]; then
    printf '%s\n' "$ARTIFACT_DIR"
    return
  fi
  printf '%s\n' "$(cd "$(dirname "$0")/../.." && pwd)/.artifacts"
}

digest() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | cut -d' ' -f1
    return
  fi
  shasum -a 256 "$1" | cut -d' ' -f1
}

check_kind() {
  local kind=$1 candidate
  for candidate in $kinds; do
    [[ "$candidate" == "$kind" ]] && return 0
  done
  fail "unknown kind: $kind"
}

check_segment() {
  [[ "$2" =~ ^[A-Za-z0-9][A-Za-z0-9._+-]*$ ]] || fail "invalid $1: $2"
}

meta_value() {
  sed -n "s/^$2=//p" "$1" | head -n 1
}

publish() {
  [[ $# -eq 4 ]] || usage
  local kind=$1 name=$2 version=$3 file=$4
  check_kind "$kind"
  check_segment name "$name"
  check_segment version "$version"
  [[ -f "$file" ]] || fail "missing file: $file"

  local dir file_name sha
  dir="$(root)/$name/$version"
  file_name=$(basename "$file")
  sha=$(digest "$file")
  if [[ -e "$dir/$meta_name" ]]; then
    [[ "$(meta_value "$dir/$meta_name" sha256)" == "$sha" ]] || fail "already published with different bytes: $name $version"
    echo "$sha"
    return
  fi

  mkdir -p "$dir"
  cp "$file" "$dir/$file_name"
  printf 'kind=%s\nfile=%s\nsha256=%s\n' "$kind" "$file_name" "$sha" >"$dir/$meta_name"
  echo "$sha"
}

resolve() {
  [[ $# -ge 3 && $# -le 4 ]] || usage
  local kind=$1 name=$2 version=$3 expected=${4:-}
  check_kind "$kind"
  check_segment name "$name"
  check_segment version "$version"

  local dir meta file_name recorded actual
  dir="$(root)/$name/$version"
  meta="$dir/$meta_name"
  [[ -f "$meta" ]] || fail "missing: $name $version"
  [[ "$(meta_value "$meta" kind)" == "$kind" ]] || fail "kind mismatch: $name $version"

  file_name=$(meta_value "$meta" file)
  recorded=$(meta_value "$meta" sha256)
  [[ -f "$dir/$file_name" ]] || fail "missing: $name $version"
  actual=$(digest "$dir/$file_name")
  [[ "$actual" == "$recorded" ]] || fail "hash mismatch: $name $version"
  [[ -z "$expected" || "$expected" == "$actual" ]] || fail "hash mismatch: $name $version"
  printf '%s\n' "$dir/$file_name"
}

[[ $# -ge 1 ]] || usage
command=$1
shift
case "$command" in
  publish) publish "$@" ;;
  resolve) resolve "$@" ;;
  *) usage ;;
esac
