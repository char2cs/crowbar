#!/usr/bin/env bash
set -uo pipefail
here=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$here/../.." && pwd)
awk_file="$here/rust-rules.awk"
changed_list=""

usage() {
  echo "usage: check-rust-rules.sh [--changed BASE] [ROOT...] | --self-test"
}

in_scope() {
  [[ -z $changed_list ]] && return 0
  grep -qxF "$1" "$changed_list"
}

has_changes_under() {
  [[ -z $changed_list ]] && return 0
  grep -qE "^$1.*(\.rs|Cargo\.toml)$" "$changed_list"
}

scan_root() {
  local root=$1 rel path base stem crate
  while IFS= read -r rel; do
    rel=${rel#./}
    path="$root/$rel"
    base=$(basename "$rel")
    stem=${base%.rs}
    crate=$(echo "/$rel" | sed -E 's#^(.*)/(src|tests)/.*#\1#; t; s#/[^/]*$##')
    case "/$rel" in */target/*) continue ;; esac
    in_scope "$scope_prefix$rel" || continue
    scan_names "$rel"
    if [[ $base == test_support.rs ]] && declared_for_tests "$path"; then check_file "$rel" "$path" test "$stem" 0 1; continue; fi
    case "/$rel" in
      */tests/support/*|*/tests/fixtures/*|*/test_support/*) check_file "$rel" "$path" test "$stem" 0 1; continue ;;
      */tests/*) scan_integration "$rel" "$path" "$stem" "$root" "$crate"; continue ;;
    esac
    if [[ $base == tests.rs || $base == *_tests.rs ]]; then
      echo "$rel:1: [test-sibling] sibling test files are banned: move the tests into an inline #[cfg(test)] mod tests {} in the source file"
      continue
    fi
    scan_source "$rel" "$path" "$base" "$stem"
  done < <(cd "$root" && find . -name '*.rs' -not -path '*/target/*' | LC_ALL=C sort)
}

declared_for_tests() {
  local file=$1 dir parent
  grep -qE '^#!\[cfg\(test\)\]' "$file" && return 0
  dir=$(dirname "$file")
  for parent in "$dir.rs" "$dir/lib.rs" "$dir/main.rs"; do
    [[ -f $parent ]] || continue
    awk 'prev ~ /^[ \t]*#\[cfg\(test\)\][ \t]*$/ && /^[ \t]*(pub(\([a-z]+\))? )?mod test_support;/ { found = 1 } { prev = $0 } END { exit !found }' "$parent" && return 0
  done
  return 1
}

unsafe_home() {
  case "$1" in
    */app/desktop/crates/platform/src/linux/*|*/app/desktop/crates/platform/src/macos/*|*/app/desktop/crates/platform/src/ios/*|*/app/mobile/ios-plugin/src/ffi.rs) echo 1 ;;
    *) echo 0 ;;
  esac
}

check_file() {
  local ri_file=0
  [[ "/$1" == */real_infra/* ]] && ri_file=1
  awk -v unsafe_home="$(unsafe_home "$2")" -v ri_file="$ri_file" -v file="$1" -v mode="$3" -v stem="$4" -v allow_unwrap="$5" -v allow_types="$6" -f "$awk_file" "$2"
  awk -v file="$1" -v lang=rust -v mode="$3" -f "$here/brace-rules.awk" "$2"
}

scan_names() {
  local comp
  while IFS= read -r comp; do
    comp=${comp%.rs}
    case "$comp" in
      util|utils|common|helper|helpers|base|misc|*_util|*_utils|*_helpers|*_helper) echo "$1:1: [module-name] '$comp' is a banned module name (util/common/helpers/base/misc)" ;;
    esac
  done < <(echo "$1" | tr '/' '\n')
}

scan_integration() {
  local rel=$1 path=$2 stem=$3 root=$4 crate=$5 depth cratename
  depth=$(echo "$rel" | sed -E 's#^(.*/)?tests/##' | tr -cd '/' | wc -c)
  if ((depth > 0)); then echo "$rel:1: [test-orphan] only tests/<name>.rs, tests/support/ and tests/fixtures/ are allowed"; return; fi
  cratename=$(basename "${crate:-$root}")
  if [[ $stem != "${cratename//-/_}" && ! -f "$root$crate/src/$stem.rs" && ! -f "$root/${crate#/}/src/$stem.rs" ]]; then
    echo "$rel:1: [test-orphan] tests/$stem.rs has no src/$stem.rs and is not the crate entry ($cratename)"
  fi
  check_file "$rel" "$path" test "$stem" 0 1
}

scan_source() {
  local rel=$1 path=$2 base=$3 stem=$4 allow_unwrap=0 allow_types=0 entry=0
  [[ $base == mod.rs ]] && echo "$rel:1: [mod-rs] mod.rs is banned; use foo.rs next to foo/"
  [[ $base == main.rs || "/$rel" == */src/bin/* ]] && allow_unwrap=1
  [[ "/$rel" == */benches/* ]] && entry=1
  [[ $base == lib.rs || $base == main.rs || $base == build.rs || "/$rel" == */src/bin/* ]] && allow_types=1 && entry=1
  if [[ $base == lib.rs ]]; then
    grep -nE '^[[:space:]]*(pub(\([^)]*\))? )?(async |const |unsafe )*(fn|impl|struct|enum|trait|union)[[:space:]<]' "$path" | while IFS=: read -r n _; do
      echo "$rel:$n: [lib-decl] lib.rs holds only mod and pub use"
    done
  fi
  awk -v unsafe_home="$(unsafe_home "$path")" -v file="$rel" -v mode=src -v stem="$stem" -v allow_unwrap="$allow_unwrap" -v allow_types="$allow_types" -v is_entry="$entry" -f "$awk_file" "$path"
  awk -v file="$rel" -v lang=rust -v mode=src -f "$here/brace-rules.awk" "$path"
}

exports_entry_function() {
  sed -nE 's/^pub use [a-z_]+::(.*);$/\1/p' "$1" | tr -d '{} ' | tr ',' '\n' | grep -qE '^[a-z_]+$'
}

scan_cargo() {
  local root=$1 toml rel dir
  while IFS= read -r toml; do
    rel=${toml#"$root"/}
    dir=$(dirname "$rel")
    [[ -f $root/$dir/src/lib.rs && ! -f $root/$dir/src/$(basename "$dir" | tr - _).rs ]] && exports_entry_function "$root/$dir/src/lib.rs" && echo "$rel:1: [entry-file] crate entry lives in src/$(basename "$dir" | tr - _).rs"
    grep -qE '^\[lints' "$toml" || [[ $dir == . ]] || echo "$rel:1: [cargo-lints] missing [lints] workspace = true"
    case "/$dir/" in
      */crates/*|*/app/*)
        if grep -qE '^[[:space:]]*anyhow[[:space:]]*(=|\.)' "$toml" && [[ $dir != *desktop/app* && $dir != app ]]; then
          echo "$rel:1: [cargo-anyhow] anyhow is for binary crates only; libraries use thiserror"
        fi ;;
    esac
    if [[ $(basename "$root") != desktop && ( $dir == crates/* || $dir == app/crates/* || $dir == */shared/* ) ]]; then
      grep -nE '^[[:space:]]*(gpui[a-z_-]*|tauri[a-z_-]*|wry|gtk[a-z0-9_-]*)[[:space:]]*(=|\.)|desktop' "$toml" | while IFS=: read -r n _; do
        echo "$rel:$n: [cargo-layer] shared crates never depend on gpui/tauri/wry/gtk or desktop/"
      done
    fi
  done < <(find "$root" -name Cargo.toml -not -path '*/target/*' -not -path '*/node_modules/*' -not -path "$root/Cargo.toml" | LC_ALL=C sort)
}

scan_layers() {
  local root=$1 layers="$here/rust-layers.txt"
  [[ -f $root/rust-layers.txt ]] && layers=$root/rust-layers.txt
  python3 -I "$here/check-layers.py" "$layers" "$root" --complete
}

scan_cycles() {
  local root=$1 srcs
  mapfile -t srcs < <(find "$root" -type d -name src -not -path '*/target/*' -not -path '*/test_support/*' | LC_ALL=C sort)
  ((${#srcs[@]})) || return 0
  python3 -I "$here/check-cycles.py" rust "${srcs[@]}" | sed "s#^$root/##"
}

scan_module_count() {
  python3 -I - "$1" "${2:-}" <<'PY'
import os, sys
root, prefix = sys.argv[1], sys.argv[2]
external = ("app/desktop/crates/gradient/", "app/desktop/crates/themepicker/")
for d, subs, files in os.walk(root):
    subs[:] = sorted(s for s in subs if s not in ("target", "node_modules"))
    rel = os.path.relpath(d, root)
    if "src" not in rel.split(os.sep): continue
    if f"{prefix}{rel}/".startswith(external): continue
    mods = {f[:-3] for f in files if f.endswith(".rs")}
    mods |= {s for s in subs if any(n.endswith(".rs") for _, _, ns in os.walk(os.path.join(d, s)) for n in ns)}
    if len(mods) > 7:
        print(f"{rel}:1: [module-count] {len(mods)} modules in one folder; at most 7, cut by responsibility")
PY
}

run_dir() {
  local root=${1%/}
  scan_root "$root"
  scan_module_count "$root" "$scope_prefix" | while IFS= read -r line; do
    has_changes_under "$scope_prefix${line%%:*}/" && echo "$line"
  done
  if has_changes_under "$scope_prefix"; then
    scan_cargo "$root"
    scan_layers "$root"
    scan_cycles "$root"
  fi
}

scan_roots() {
  local r abs rel
  for r in "$@"; do
    [[ -d $r ]] || continue
    abs=$(cd "$r" && pwd)
    rel=${abs#"$repo"/}
    scope_prefix="$rel/"
    run_dir "$abs" | sed -E "s#^([^ :]+:[0-9]+: \\[)#$rel/\\1#"
  done | awk '!seen[$0]++'
}

crowd() {
  local dir=$1 count=$2 index
  mkdir -p "$dir"
  for index in $(seq 1 "$count"); do
    : >"$dir/m$index.rs"
  done
}

module_count_self_test() {
  local tmp out want
  tmp=$(mktemp -d)
  crowd "$tmp/crates/seven/src" 7
  crowd "$tmp/crates/eight/src" 8
  crowd "$tmp/crates/gradient/src" 8
  crowd "$tmp/crates/themepicker/src/nested" 8
  out=$(scan_module_count "$tmp" app/desktop/)
  rm -rf "$tmp"
  want="crates/eight/src:1: [module-count] 8 modules in one folder; at most 7, cut by responsibility"
  [[ $out == "$want" ]] && { echo "ok   module-count limit and external libraries"; return 0; }
  echo "FAIL module-count limit and external libraries"
  echo "$out"
  return 1
}

self_test() {
  local td="$here/testdata/rust-rules" rc=0 out case_dir tag tmp
  scope_prefix=""
  out=$(run_dir "$td/good" 2>&1)
  if [[ -n $out ]]; then echo "FAIL good fixture reported:"; echo "$out"; rc=1; else echo "ok   good: clean"; fi
  for case_dir in "$td"/bad/*/; do
    tag=$(basename "$case_dir"); tag=${tag%%--*}
    out=$(run_dir "$case_dir" 2>&1)
    if grep -q "\[$tag\]" <<<"$out"; then echo "ok   bad/$tag"; else echo "FAIL bad/$tag not detected"; echo "$out"; rc=1; fi
  done
  out=$(scan_roots "$td/bad/module-count" "$td/bad/module-count/crates/c" | grep -c '\[module-count\]')
  if [[ $out == 1 ]]; then echo "ok   module-count reported once"; else echo "FAIL module-count reported $out times"; rc=1; fi
  tmp=$(mktemp -d); mkdir -p "$tmp/src"
  { echo "pub trait Port {"; seq 1 12 | sed 's/.*/    fn m&(\&self);/'; echo "}"; } >"$tmp/src/port.rs"
  out=$(run_dir "$tmp" 2>&1); rm -rf "$tmp"
  if grep -q '\[trait-size\]' <<<"$out"; then echo "FAIL 12-method trait flagged"; rc=1; else echo "ok   trait-size (12 methods)"; fi
  tmp=$(mktemp -d); mkdir -p "$tmp/src"
  seq 1 501 | sed 's/.*/const X: u32 = 1;/' >"$tmp/src/big.rs"
  out=$(run_dir "$tmp" 2>&1); rm -rf "$tmp"
  if grep -q '\[size\]' <<<"$out"; then echo "ok   size (501 lines)"; else echo "FAIL size not detected"; rc=1; fi
  module_count_self_test || rc=1
  exit $rc
}

collect_changed() {
  local base=$1
  changed_list=$(mktemp)
  {
    git -C "$repo" diff --name-only --diff-filter=ACMR "$base" --
    git -C "$repo" ls-files --others --exclude-standard
  } | sort -u >"$changed_list"
}

roots=()
base=""
while (($#)); do
  case $1 in
    --self-test) self_test ;;
    --changed) base=$2; shift 2 ;;
    -h|--help) usage; exit 0 ;;
    *) roots+=("$1"); shift ;;
  esac
done
((${#roots[@]})) || roots=("$repo/app/crates" "$repo/app/desktop" "$repo/app/mobile/crates" "$repo/app/mobile/src-tauri" "$repo/app/mobile/ios-plugin")
[[ -n $base ]] && collect_changed "$base"
trap '[[ -n $changed_list ]] && rm -f "$changed_list"' EXIT
findings=$(mktemp)
scan_roots "${roots[@]}" >"$findings"
cat "$findings"
count=$(wc -l <"$findings")
rm -f "$findings"
((count)) && echo "check-rust-rules: $count findings"
((count == 0))
