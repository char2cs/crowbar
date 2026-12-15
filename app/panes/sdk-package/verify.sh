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
  "import { PaneClient, events, modal, open, panel, request, settings, shellChannel, followTheme, popShellMenu, type PaneToast, type SettingValues } from '@crowbar/pane-sdk'" \
  "export const used = [modal, settings, PaneClient, shellChannel, followTheme, popShellMenu, request, open, panel, events]" \
  "export type Used = [PaneToast, SettingValues]" >check.ts
printf '%s\n' \
  '{"compilerOptions":{"target":"ES2022","lib":["ES2022","DOM"],"module":"ESNext","moduleResolution":"bundler","strict":true,"noEmit":true},"files":["check.ts"]}' >tsconfig.json
(cd "$panes" && bunx tsc -p "$project/tsconfig.json")
