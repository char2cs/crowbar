#!/usr/bin/env bash
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
work=$(mktemp -d)
tree="$work/tree"
export ARTIFACT_DIR="$work/store"
export TMPDIR="$work"
script="$tree/tools/scripts/bundle.sh"
failures=0

check() {
	local label=$1 want=$2
	shift 2
	local out got=0
	out=$("$@" 2>&1) || got=$?
	if [[ "$want" == "ok" && $got -ne 0 ]] || [[ "$want" == "fail" && $got -eq 0 ]]; then
		echo "FAIL $label: $out"
		failures=$((failures + 1))
		return
	fi
	echo "ok   $label"
}

expect() {
	local label=$1 want=$2 got=$3
	if [[ "$got" != "$want" ]]; then
		echo "FAIL $label: got '$got' want '$want'"
		failures=$((failures + 1))
		return
	fi
	echo "ok   $label"
}

extension() {
	local name=$1 version=$2 body=$3
	mkdir -p "$tree/extensions/$name"
	printf 'id: %s\nversion: %s\n' "$name" "$version" >"$tree/extensions/$name/crowbar.extension.yaml"
	printf 'ARTIFACT_DIR ?= %s\npack:\n\tmkdir -p $(ARTIFACT_DIR)/.work/%s/package\n\tprintf %s >$(ARTIFACT_DIR)/.work/%s/package/%s-%s.crowbar-ext\n' \
		"$ARTIFACT_DIR" "$name" "$body" "$name" "$name" "$version" >"$tree/extensions/$name/Makefile"
}

lock() {
	local file=$1
	shift
	printf '%s\n' "$@" >"$file"
}

columns() {
	awk '{ printf "%s %s %s|", $1, $2, $3 }' "$1"
}

listing() {
	(cd "$1" && ls) | tr '\n' ' '
}

mkdir -p "$tree/tools/scripts"
cp "$here/bundle.sh" "$here/artifact.sh" "$tree/tools/scripts/"
extension alpha 1.0.0 alpha-bytes
extension beta 2.0.0 beta-bytes

lock "$work/two.lock" 'alpha on - -' 'beta off - -'
check "an unpinned list is not pinned" fail bash "$script" pinned "$work/two.lock"
check "an unpinned list cannot be staged" fail bash "$script" stage "$work/two.lock" "$work/stage"
check "build packs and pins every line" ok bash "$script" build "$work/two.lock"
expect "a pin keeps on and off" "alpha on 1.0.0|beta off 2.0.0|" "$(columns "$work/two.lock")"
check "a built list is pinned" ok bash "$script" pinned "$work/two.lock"
check "stage takes every line" ok bash "$script" stage "$work/two.lock" "$work/stage"
expect "the stage holds both and their index" "alpha.crowbar-ext beta.crowbar-ext index " "$(listing "$work/stage")"
expect "the index is the list" "$(cat "$work/two.lock")" "$(cat "$work/stage/index")"

lock "$work/one.lock" "$(head -n 1 "$work/two.lock")"
check "stage again with one dropped" ok bash "$script" stage "$work/one.lock" "$work/stage"
expect "a dropped package is not left behind" "alpha.crowbar-ext index " "$(listing "$work/stage")"

lock "$work/missing.lock" "$(head -n 1 "$work/two.lock")" 'gamma on 1.0.0 0000'
check "a package that is missing fails the stage" fail bash "$script" stage "$work/missing.lock" "$work/stage"
expect "a failed stage leaves the last one" "alpha.crowbar-ext index " "$(listing "$work/stage")"

printf 'tampered' >>"$ARTIFACT_DIR/beta/2.0.0/beta-2.0.0.crowbar-ext"
check "a broken package fails the stage" fail bash "$script" stage "$work/two.lock" "$work/stage"
expect "and leaves the last one" "alpha.crowbar-ext index " "$(listing "$work/stage")"

check "a line that is neither on nor off is refused" fail bash "$script" stage <(echo 'alpha maybe 1.0.0 0000') "$work/stage"
check "an empty list is refused" fail bash "$script" stage /dev/null "$work/stage"
check "pinning a name the list lacks fails" fail bash "$script" pin "$work/one.lock" gamma 1.0.0 "$work/two.lock"

lock "$work/absent.lock" 'delta off - -'
check "a name without its directory fails the build" fail bash "$script" build "$work/absent.lock"
extension delta 1.0.0 delta-bytes
printf 'id: other\nversion: 1.0.0\n' >"$tree/extensions/delta/crowbar.extension.yaml"
check "a manifest with another id fails the build" fail bash "$script" build "$work/absent.lock"
printf 'pack:\n\tfalse\n' >"$tree/extensions/delta/Makefile"
printf 'id: delta\nversion: 1.0.0\n' >"$tree/extensions/delta/crowbar.extension.yaml"
check "a package that cannot be built fails the build" fail bash "$script" build "$work/absent.lock"

lock "$work/dev.lock" 'alpha on - -'
check "local builds into a store of its own" ok bash "$script" local "$work/dev.lock" "$work/local"
check "and pins the copy there" ok bash "$script" pinned "$work/local/bundled-extensions.lock"
expect "not the list it was given" "alpha on - -" "$(cat "$work/dev.lock")"
extension alpha 1.0.0 changed-bytes
check "local again takes other bytes of the same version" ok bash "$script" local "$work/dev.lock" "$work/local"
check "what it pinned can be staged" ok env ARTIFACT_DIR="$work/local" bash "$script" stage "$work/local/bundled-extensions.lock" "$work/stage"

if ((failures)); then
	echo "bundle: $failures failed"
	exit 1
fi
echo "bundle: all passed"
