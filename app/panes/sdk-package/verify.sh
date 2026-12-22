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
  "import { PaneClient, events, modal, open, panel, request, settings, shellChannel, followTheme, popShellMenu, page, type PaneToast, type SettingValues } from '@crowbar/pane-sdk'" \
  "export const used = [modal, settings, PaneClient, shellChannel, followTheme, popShellMenu, request, open, page, panel, events]" \
  "export type Used = [PaneToast, SettingValues]" >check.ts
node --input-type=module -e "await import('@crowbar/pane-sdk')"
for modes in ESNext:bundler NodeNext:NodeNext; do
  printf '{"compilerOptions":{"target":"ES2022","lib":["ES2022","DOM"],"module":"%s","moduleResolution":"%s","strict":true,"noEmit":true},"files":["check.ts"]}\n' \
    "${modes%:*}" "${modes#*:}" >tsconfig.json
  (cd "$panes" && bunx tsc -p "$project/tsconfig.json")
done
