#!/usr/bin/env bash
set -euo pipefail
[[ $CARGO_PACKAGER_FORMAT == dmg ]] || exit 0
codesign --force --sign - "$APP_BUNDLE/Contents/MacOS/crowbar-api"
codesign --force --sign - "$APP_BUNDLE"
