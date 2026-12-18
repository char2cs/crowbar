#!/usr/bin/env bash
set -uo pipefail
here=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$here/../.." && pwd)
awk_file="$here/ts-rules.awk"
max_lines=500
changed_list=""
pkg_prefix=""

usage() {
  echo "usage: check-ts-rules.sh [--changed BASE] [ROOT...] | --self-test"
}

fail() { echo "$1"; }

kebab() { [[ $1 =~ ^[a-z0-9]+(-[a-z0-9]+)*(\.[a-z0-9]+(-[a-z0-9]+)*)*$ ]]; }

in_scope() {
  [[ -z $changed_list ]] && return 0
  grep -qxF "$pkg_prefix$1" "$changed_list"
}

package_root() {
  if [[ $(basename "$1") == src ]]; then dirname "$1"; else echo "$1"; fi
}

list_files() {
  local pkg=$1 sub=$2 rel
  if git -C "$pkg" rev-parse --is-inside-work-tree >/dev/null 2>&1; then
    git -C "$pkg" -c core.quotePath=false ls-files -co --exclude-standard -z -- "$sub" | while IFS= read -r -d '' rel; do
      [[ -f $pkg/$rel ]] && printf '%s\0' "$rel"
    done | grep -zE '\.tsx?$' | grep -zvE '(^|/)(node_modules|dist)/' | LC_ALL=C sort -z
    return 0
  fi
  (cd "$pkg" && find "$sub" -type f \( -name '*.ts' -o -name '*.tsx' \) -not -path '*/node_modules/*' -not -path '*/dist/*' -print0 2>/dev/null | sed -z 's#^\./##' | LC_ALL=C sort -z)
}

route_name() {
  local rel=$1 stem=$2
  [[ $rel == src/routes/* || $rel == src/__tests__/routes/* ]] || return 1
  case $stem in
    \$*) [[ ${stem#\$} =~ ^[A-Za-z][A-Za-z0-9]*(\.[a-z0-9]+(-[a-z0-9]+)*)*$ ]] ;;
    __*) kebab "${stem#__}" ;;
    _*) kebab "${stem#_}" ;;
    *) return 1 ;;
  esac
}

check_names() {
  local rel=$1 base=$2 comp
  kebab "${base%.*}" || route_name "$rel" "${base%.*}" || fail "$rel:1: [file-name] '$base' must be kebab-case"
  for comp in $(echo "$rel" | tr '/' ' '); do
    case "${comp%%.*}" in util|utils|common|helper|helpers|base|misc|*-util|*-utils|*-helper|*-helpers) fail "$rel:1: [module-name] '$comp' is a banned name (util/common/helpers/base/misc)" ;; esac
  done
}

check_test_placement() {
  local pkg=$1 rel=$2 base=$3 want
  [[ $rel == src/__tests__/* ]] || fail "$rel:1: [test-location] tests live in src/__tests__/ mirroring src/"
  if [[ $base =~ -(coverage|extra|gaps)\.test\. ]]; then
    fail "$rel:1: [test-scenario] extend the unit's test file instead of <unit>-<scenario>.test.ts"
    return
  fi
  want=${rel#src/__tests__/}
  want=${want%.test.ts*}
  [[ -f $pkg/src/$want.ts || -f $pkg/src/$want.tsx || -f $pkg/src/$want/index.ts || -f $pkg/src/$want/index.tsx || -f $pkg/$want.ts || -f $pkg/src/$want.css ]] \
    || fail "$rel:1: [test-orphan] no src/$want.ts(x) for this test"
}

check_source_companions() {
  local pkg=$1 rel=$2 base=$3 name
  if [[ $rel == src/* && $base != index.ts && $base != index.tsx ]] && grep -qE '(function|=>)' "$pkg/$rel"; then
    name=${rel#src/}
    name=${name%.ts*}
    [[ -f $pkg/src/__tests__/$name.test.ts || -f $pkg/src/__tests__/$name.test.tsx ]] || fail "$rel:1: [test-missing] needs src/__tests__/$name.test.ts(x)"
  fi
  if [[ $base == index.ts || $base == index.tsx ]] && ! grep -qE '(function|class|=>|interface|type) ' "$pkg/$rel"; then
    fail "$rel:1: [barrel] index file that only re-exports: import from the defining module"
  fi
}

scan_file() {
  local pkg=$1 rel=$2 base stem mode=src lines
  base=$(basename "$rel")
  stem=${base%.*}
  check_names "$rel" "$base"
  if [[ $rel == src/__tests__/* || $base == *.test.ts || $base == *.test.tsx ]]; then
    mode=test
    if [[ $rel == */__fixtures__/* || $rel == */__mocks__/* || $rel == */test-support/* || $rel == src/__tests__/setup* ]]; then return; fi
    check_test_placement "$pkg" "$rel" "$base"
  fi
  lines=$(grep -cvE '^[[:space:]]*$' "$pkg/$rel")
  if ((lines > max_lines)) && [[ $mode == src ]]; then fail "$rel:1: [size] $lines lines (max $max_lines); split by concept"; fi
  awk -v file="$rel" -v mode="$mode" -v stem="$stem" -f "$awk_file" "$pkg/$rel"
  awk -v file="$rel" -v lang=ts -v mode="$mode" -f "$here/brace-rules.awk" "$pkg/$rel"
  if [[ $mode == src ]]; then check_source_companions "$pkg" "$rel" "$base"; fi
}

scan_root() {
  local root=${1%/} pkg sub rel
  local src_files=() changed=()
  pkg=$(package_root "$root")
  sub=${root#"$pkg"}
  sub=${sub#/}
  [[ -z $sub ]] && sub=.
  while IFS= read -r -d '' rel; do
    [[ -z $rel ]] && continue
    case "$rel" in node_modules/*|*.d.ts|*/generated/*|*.config.ts|*.config.js) continue ;; esac
    in_scope "$rel" || continue
    scan_file "$pkg" "$rel"
    changed+=("$rel")
    [[ $rel != *.test.ts && $rel != *.test.tsx && $rel != src/__tests__/* ]] && src_files+=("$rel")
  done < <(list_files "$pkg" "$sub")
  ((${#src_files[@]})) && python3 -I "$here/check-cycles.py" layer "$pkg" "${src_files[@]}"
  if [[ -z $changed_list ]]; then
    python3 -I "$here/check-cycles.py" ts "$pkg"
  elif ((${#changed[@]})); then
    python3 -I "$here/check-cycles.py" ts "$pkg" "${changed[@]}"
  fi
}

route_self_test() {
  local tmp out rc=0 path
  tmp=$(mktemp -d)
  for path in src/routes/__root.tsx src/routes/_shell.tsx 'src/routes/$wsId.tsx' src/__tests__/routes/__root.test.tsx 'src/__tests__/routes/$wsId.test.tsx'; do
    mkdir -p "$tmp/$(dirname "$path")"
    echo 'export const route = 1' >"$tmp/$path"
  done
  mkdir -p "$tmp/src/lib" "$tmp/src/routes"
  echo 'export const route = 1' >"$tmp/src/lib/_shell.ts"
  echo 'export const route = 1' >"$tmp/src/routes/_my_page.tsx"
  echo 'export const route = 1' >"$tmp/src/routes/___triple.tsx"
  out=$(scan_root "$tmp" 2>&1); rm -rf "$tmp"
  grep -E 'routes/(__root|_shell|\$wsId)[^:]*:1: \[file-name\]' <<<"$out" && rc=1
  for path in "src/lib/_shell.ts" "src/routes/_my_page.tsx" "src/routes/___triple.tsx"; do
    grep -q "$path:1: \[file-name\]" <<<"$out" || { echo "FAIL route name $path not flagged"; rc=1; }
  done
  ((rc == 0)) && echo "ok   route file names"
  return $rc
}

git_self_test() {
  local tmp out rc=0 bad
  tmp=$(mktemp -d); mkdir -p "$tmp/src"
  bad=$(seq 1 501 | sed 's/.*/export const x = 1/')
  echo '*.gen.ts' >"$tmp/.gitignore"
  echo "$bad" >"$tmp/src/ignored.gen.ts"
  echo "$bad" >"$tmp/src/untracked.ts"
  echo "$bad" >"$tmp/src/tracked.ts"
  git -C "$tmp" init -q && git -C "$tmp" add src/tracked.ts
  out=$(scan_root "$tmp/src" 2>&1); rm -rf "$tmp"
  grep -q 'ignored.gen.ts' <<<"$out" && { echo "FAIL ignored file reported"; rc=1; }
  grep -q 'untracked.ts:1: \[size\]' <<<"$out" || { echo "FAIL untracked file not reported"; rc=1; }
  grep -q '[^n]tracked.ts:1: \[size\]\|^tracked.ts:1: \[size\]' <<<"$out" || { echo "FAIL tracked file not reported"; rc=1; }
  ((rc == 0)) && echo "ok   git-ignored files skipped"
  return $rc
}

self_test() {
  local td="$here/testdata/ts-rules" rc=0 out d tag tmp
  out=$(scan_root "$td/good" 2>&1)
  if [[ -n $out ]]; then echo "FAIL good fixture reported:"; echo "$out"; rc=1; else echo "ok   good: clean"; fi
  for d in "$td"/bad/*/; do
    tag=$(basename "$d"); tag=${tag%%--*}
    out=$(scan_root "$d" 2>&1)
    if grep -q "\[$tag\]" <<<"$out"; then echo "ok   bad/$tag"; else echo "FAIL bad/$tag not detected"; echo "$out"; rc=1; fi
  done
  route_self_test || rc=1
  tmp=$(mktemp -d); mkdir -p "$tmp/src"
  seq 1 501 | sed 's/.*/export const x = 1/' >"$tmp/src/big.ts"
  out=$(scan_root "$tmp" 2>&1); rm -rf "$tmp"
  if grep -q '\[size\]' <<<"$out"; then echo "ok   size (501 lines)"; else echo "FAIL size not detected"; rc=1; fi
  git_self_test || rc=1
  exit $rc
}

collect_changed() {
  changed_list=$(mktemp)
  {
    git -C "$repo" diff --name-only --diff-filter=ACMR "$1" --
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
((${#roots[@]})) || roots=("$repo/app/panes/src" "$repo/extensions/git/ui")
[[ -n $base ]] && collect_changed "$base"
trap '[[ -n $changed_list ]] && rm -f "$changed_list"' EXIT
findings=$(mktemp)
for r in "${roots[@]}"; do
  [[ -d $r ]] || continue
  abs=$(cd "$r" && pwd)
  pkg=$(package_root "$abs")
  pkg_prefix=${pkg#"$repo"/}/
  scan_root "$abs" | sed -E "s#^([^ :]+:[0-9]+: \\[)#$pkg_prefix\\1#" >>"$findings"
done
cat "$findings"
count=$(wc -l <"$findings")
rm -f "$findings"
((count)) && echo "check-ts-rules: $count findings"
((count == 0))
