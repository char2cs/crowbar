#!/usr/bin/env bash
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$here/../.." && pwd)"
artifact="$here/artifact.sh"
store="${ARTIFACT_DIR:-$repo/.artifacts}"
local_lock=bundled-extensions.lock

usage() {
  echo "usage: bundle.sh pack <lock> [publish-dir]"
  echo "       bundle.sh build <lock> [publish-dir]"
  echo "       bundle.sh local <lock> <dir>"
  echo "       bundle.sh pin <lock> <name> <version> <package>"
  echo "       bundle.sh pinned <lock>"
  echo "       bundle.sh stage <lock> <stage-dir>"
  exit 2
}

fail() {
  echo "bundle: $*" >&2
  exit 1
}

fresh() {
  mktemp -d "${TMPDIR:-/tmp}/bundle-$1.XXXXXX"
}

absolute() {
  case $1 in
    /*) printf '%s\n' "$1" ;;
    *) printf '%s/%s\n' "$PWD" "$1" ;;
  esac
}

manifest_value() {
  sed -n "s/^$2:[[:space:]]*\([^[:space:]#]*\).*/\1/p" "$1" | head -n 1
}

lines() {
  local lock=$1 name start version sha count=0
  while read -r name start version sha || [[ -n $name ]]; do
    [[ -n $name ]] || continue
    [[ $start == on || $start == off ]] || fail "$name is neither on nor off in $lock"
    printf '%s %s %s %s\n' "$name" "$start" "${version:--}" "${sha:--}"
    count=$((count + 1))
  done <"$lock"
  ((count)) || fail "nothing is listed in $lock"
}

require_pinned() {
  [[ $2 != - && $3 != - ]] || fail "$1 is not pinned; run make dev-api or make build at the repository root"
}

pinned() {
  local listed name start version sha
  listed=$(lines "$1")
  while read -r name start version sha; do
    [[ $version != - && $sha != - ]] || return 1
  done <<<"$listed"
}

pin() {
  local lock=$1 name=$2 version=$3 package=$4 sha rewritten
  awk -v name="$name" '$1 == name { found = 1 } END { exit !found }' "$lock" || fail "$name is not listed in $lock"
  sha=$("$artifact" publish extension "$name" "$version" "$package")
  rewritten=$(awk -v name="$name" -v version="$version" -v sha="$sha" '$1 == name { $3 = version; $4 = sha } { print }' "$lock")
  printf '%s\n' "$rewritten" >"$lock"
}

pack_one() {
  local name=$1 publish=$2 source="$repo/extensions/$1" id version package
  [[ -f "$source/crowbar.extension.yaml" ]] || fail "$name is listed but extensions/$name holds no extension"
  id=$(manifest_value "$source/crowbar.extension.yaml" id)
  [[ $id == "$name" ]] || fail "extensions/$name declares the id $id"
  version=$(manifest_value "$source/crowbar.extension.yaml" version)
  package="$store/.work/$name/package/$name-$version.crowbar-ext"
  make -C "$source" pack ${publish:+PUBLISH_DIR="$publish"} >&2
  [[ -f $package ]] || fail "extensions/$name did not pack $package"
  printf '%s %s\n' "$version" "$package"
}

pack() {
  local lock=$1 publish=${2:-} pinning=${3:-} listed name start version sha packed package
  [[ -z $publish ]] || publish=$(absolute "$publish")
  listed=$(lines "$lock")
  while read -r name start version sha; do
    packed=$(pack_one "$name" "$publish")
    [[ -n $pinning ]] || continue
    read -r version package <<<"$packed"
    ARTIFACT_DIR="${publish:-$store}" pin "$lock" "$name" "$version" "$package"
  done <<<"$listed"
}

swap() {
  local new=$1 dir=$2
  if [[ -e $dir ]]; then
    mv "$dir" "$(fresh old)/"
  fi
  mkdir -p "$(dirname "$dir")"
  mv "$new" "$dir"
}

build_local() {
  local lock=$1 dir=$2 new
  new=$(fresh local)
  cp "$lock" "$new/$local_lock"
  chmod u+w "$new/$local_lock"
  pack "$new/$local_lock" "$new" pinning
  chmod 755 "$new"
  swap "$new" "$dir"
}

stage() {
  local lock=$1 dir=$2 new listed name start version sha package
  listed=$(lines "$lock")
  new=$(fresh stage)
  while read -r name start version sha; do
    require_pinned "$name" "$version" "$sha"
    package=$("$artifact" resolve extension "$name" "$version" "$sha")
    cp "$package" "$new/$name.crowbar-ext"
  done <<<"$listed"
  printf '%s\n' "$listed" >"$new/index"
  chmod 755 "$new"
  swap "$new" "$dir"
}

main() {
  local command=${1:-}
  [[ -n $command ]] || usage
  shift
  case $command in
    pack) [[ $# -ge 1 && $# -le 2 ]] || usage; pack "$1" "${2:-}" ;;
    build) [[ $# -ge 1 && $# -le 2 ]] || usage; pack "$1" "${2:-}" pinning ;;
    local) [[ $# -eq 2 ]] || usage; build_local "$1" "$2" ;;
    pin) [[ $# -eq 4 ]] || usage; pin "$@" ;;
    pinned) [[ $# -eq 1 ]] || usage; pinned "$1" ;;
    stage) [[ $# -eq 2 ]] || usage; stage "$1" "$2" ;;
    *) usage ;;
  esac
}

main "$@"
