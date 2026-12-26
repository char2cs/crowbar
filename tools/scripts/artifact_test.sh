#!/usr/bin/env bash
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
script="$here/artifact.sh"
fixture="$here/testdata/artifact/package.wit"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export ARTIFACT_DIR="$work/store"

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

expect_output() {
  local label=$1 want=$2
  shift 2
  local got
  got=$("$@" 2>&1) || true
  if [[ "$got" != "$want" ]]; then
    echo "FAIL $label: got '$got' want '$want'"
    failures=$((failures + 1))
    return
  fi
  echo "ok   $label"
}

want_sha=$("$script" publish wit crowbar-extension 1.0.0 "$fixture")
resolved="$ARTIFACT_DIR/crowbar-extension/1.0.0/package.wit"

expect_output "published sha matches stored file" "$want_sha" bash -c "sha256sum '$resolved' 2>/dev/null | cut -d' ' -f1 || shasum -a 256 '$resolved' | cut -d' ' -f1"
expect_output "resolve prints path" "$resolved" "$script" resolve wit crowbar-extension 1.0.0
expect_output "resolve with matching sha" "$resolved" "$script" resolve wit crowbar-extension 1.0.0 "$want_sha"
check "resolve with wrong sha" fail "$script" resolve wit crowbar-extension 1.0.0 0000
check "resolve wrong kind" fail "$script" resolve extkit crowbar-extension 1.0.0
check "resolve missing version" fail "$script" resolve wit crowbar-extension 2.0.0
expect_output "republish of identical bytes is a no-op" "$want_sha" "$script" publish wit crowbar-extension 1.0.0 "$fixture"
printf 'changed\n' >"$work/changed.wit"
check "republish of different bytes refused" fail "$script" publish wit crowbar-extension 1.0.0 "$work/changed.wit"
check "unknown kind" fail "$script" publish bogus x 1.0.0 "$fixture"
check "missing file" fail "$script" publish wit x 1.0.0 "$work/none"
check "path traversal name" fail "$script" publish wit ../x 1.0.0 "$fixture"
check "no arguments" fail "$script"

for kind in extkit pane-sdk extension; do
  check "publish $kind" ok "$script" publish "$kind" "pkg-$kind" 0.1.0 "$fixture"
  check "resolve $kind" ok "$script" resolve "$kind" "pkg-$kind" 0.1.0
done

echo tampered >>"$resolved"
check "resolve tampered" fail "$script" resolve wit crowbar-extension 1.0.0

if [[ $failures -ne 0 ]]; then
  echo "$failures failed"
  exit 1
fi
echo "artifact: ok"
