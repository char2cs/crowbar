#!/usr/bin/env bash
set -uo pipefail
here=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$here/../.." && pwd)
base=""
status=0
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

usage() {
  echo "usage: check-standards.sh [--changed BASE] | --self-test"
}

existing() {
  local dir
  for dir in "$@"; do
    [[ -d $repo/$dir ]] && echo "$dir"
  done
}

changed_paths() {
  {
    git -C "$repo" diff --name-only --diff-filter=ACMR "$base" --
    git -C "$repo" ls-files --others --exclude-standard
  } | sort -u >"$work/changed"
}

only_changed() {
  if [[ -z $base ]]; then cat; return; fi
  awk -F: 'NR == FNR { changed[$0]; next } ($1 in changed)' "$work/changed" -
}

run_rabbyte() {
  local check=$1 roots out code flags=()
  shift
  [[ $check == nogit ]] && flags=(--allow tools/rabbyte/nogit-allowlist.txt)
  mapfile -t roots < <(existing "$@")
  ((${#roots[@]})) || return 0
  echo "== rabbyte $check ${roots[*]}"
  out=$(cd "$repo" && "$work/rabbyte" "$check" ${flags[@]+"${flags[@]}"} "${roots[@]}" 2>&1)
  code=$?
  if ((code == 2)); then echo "$out"; status=1; return; fi
  [[ $check == folders ]] || out=$(only_changed <<<"$out")
  [[ -z $out ]] && return
  echo "$out"
  status=1
}

run_script() {
  local script=$1
  shift
  echo "== $script $*"
  bash "$here/$script" "$@" || status=1
}

self_test() {
  local script rc=0
  for script in check-rust-rules.sh check-ts-rules.sh check-swift-rules.sh; do
    echo "== $script --self-test"
    bash "$here/$script" --self-test || rc=1
  done
  exit $rc
}

changed_args=()
while (($#)); do
  case $1 in
    --changed) base=$2; changed_args=(--changed "$2"); shift 2 ;;
    --self-test) self_test ;;
    -h|--help) usage; exit 0 ;;
    *) usage; exit 2 ;;
  esac
done

[[ -n $base ]] && changed_paths
(cd "$repo/tools/rabbyte" && go build -o "$work/rabbyte" .) || exit 2

run_rabbyte go api extensions tools/rabbyte
run_rabbyte comments api app extensions tools .github
run_rabbyte tree api
run_rabbyte folders api app extensions tools
run_rabbyte layers api
run_rabbyte nogit api app/desktop app/crates app/mobile/crates
[[ -n $base ]] && run_rabbyte nogit app/panes/src
run_rabbyte crossfolder .
run_rabbyte contrast app/panes/src/styles/theme
run_script check-rust-rules.sh ${changed_args[@]+"${changed_args[@]}"}
run_script check-ts-rules.sh ${changed_args[@]+"${changed_args[@]}"} "$repo/app/panes/src" "$repo/extensions/git/ui"
swift_changed() { [[ -z $base ]] || git -C "$repo" diff --name-only "$base" -- app/mobile/{Sources,Tests,.swiftlint.yml,.swift-format,.gitignore} | grep -q .; }
swift_changed && run_script check-swift-rules.sh app/mobile

((status)) && echo "check-standards: FAILED" || echo "check-standards: clean"
exit $status
