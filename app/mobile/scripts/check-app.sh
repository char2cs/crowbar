#!/usr/bin/env bash
set -euo pipefail

usage='check-app.sh <Crowbar.app> <version> <build>'
app=${1:?$usage}
version=${2:?$usage}
build=${3:?$usage}

die() {
  echo "$*" >&2
  exit 1
}

expect() {
  local got
  got=$(/usr/libexec/PlistBuddy -c "Print :$1" "$app/Info.plist")
  [[ $got == "$2" ]] || die "$1 is $got, expected $2"
}

expect_loads() {
  local got
  got=$(plutil -extract NSAppTransportSecurity json -o - "$app/Info.plist" | jq -c .)
  [[ $got == "$1" ]] || die "NSAppTransportSecurity is $got, expected $1"
}

[[ -d $app ]] || die "no app at $app"
expect CFBundleShortVersionString "$version"
expect CFBundleVersion "$build"
expect_loads '{"NSAllowsArbitraryLoadsInWebContent":true}'
bash "$(dirname "$0")/check-pages.sh" "$app/dist-panes"
bash "$(dirname "$0")/check-privacy.sh" "$app"
[[ ! -e $app/dist ]] || die "$app still packs the old single page (dist)"

catalog=$(xcrun assetutil --info "$app/Assets.car")
jq -e 'any(.[]; .Name == "crowbar")' <<<"$catalog" >/dev/null || die "the icon is missing in $app/Assets.car"
echo "icon appearances: $(jq -c '[.[] | select(.Name == "crowbar") | .Appearance // "default"] | unique' <<<"$catalog")"
