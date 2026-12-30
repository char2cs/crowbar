#!/usr/bin/env bash
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
panes=$(cd "$here/.." && pwd)
scripts=$(cd "$panes/../../tools/scripts" && pwd)
version=$(node -p "require('$here/package.json').version")

tarball=$("$scripts/artifact.sh" resolve pane-sdk pane-sdk "$version")
project=$(mktemp -d)
trap 'rm -rf "$project"' EXIT

cd "$project"
printf '{"name":"consumer","private":true,"type":"module"}\n' >package.json
npm install --silent --no-audit --no-fund "$tarball"
printf '%s\n' \
  "import { PaneClient, events, modal, open, panel, request, settings, shellChannel, followTheme, popShellMenu, page, onParams, openFile, openRow, openThread, newThread, openSettings, openLink, type PaneToast, type SettingValues, type NewThreadRequest, type PaneParams } from '@crowbar/pane-sdk'" \
  "export const used = [modal, settings, PaneClient, shellChannel, followTheme, popShellMenu, request, open, page, panel, events, onParams, openFile, openRow, openThread, newThread, openSettings, openLink]" \
  "export type Used = [PaneToast, SettingValues, NewThreadRequest, PaneParams]" >check.ts
node --input-type=module -e "await import('@crowbar/pane-sdk')"
dist=node_modules/@crowbar/pane-sdk/dist
node -e "require.resolve('@crowbar/pane-sdk/fonts.css')"
for family in 'Cal Sans UI' 'Geist Mono' 'Instrument Serif'; do
  grep -q "font-family: '$family';" "$dist/fonts.css"
done
faces=$(grep -c '@font-face' "$dist/fonts.css")
test "$(grep -c 'font-display: swap;' "$dist/fonts.css")" -eq "$faces"
sed -n "s/.*url(\(['\"]\{0,1\}\)\([^'\")]*\).*/\2/p" "$dist/fonts.css" | while read -r file; do
  test -s "$dist/$file"
done
for license in CalSans-OFL-1.1.txt Geist-OFL-1.1.txt InstrumentSerif-OFL-1.1.txt; do
  grep -q 'SIL OPEN FONT LICENSE' "$dist/licenses/$license"
done
for modes in ESNext:bundler NodeNext:NodeNext; do
  printf '{"compilerOptions":{"target":"ES2022","lib":["ES2022","DOM"],"module":"%s","moduleResolution":"%s","strict":true,"noEmit":true},"files":["check.ts"]}\n' \
    "${modes%:*}" "${modes#*:}" >tsconfig.json
  (cd "$panes" && bunx tsc -p "$project/tsconfig.json")
done
