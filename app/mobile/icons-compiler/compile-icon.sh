#!/usr/bin/env bash
set -euo pipefail

if [[ "$(uname)" != "Darwin" ]]; then
  echo "Icon compilation skipped (macOS only)"
  exit 0
fi

xcode_major() {
  local version_output
  version_output=$(xcodebuild -version 2>/dev/null || true)
  printf '%s\n' "$version_output" | sed -n '1s/[^0-9]*\([0-9][0-9]*\).*/\1/p'
}

XCODE_MAJOR=$(xcode_major)

XCODE_SEARCH_DIR="${XCODE_SEARCH_DIR:-/Applications}"
if [[ "${XCODE_MAJOR:-0}" -lt 26 ]]; then
  CANDIDATE=$(ls -d "$XCODE_SEARCH_DIR"/Xcode_26*.app "$XCODE_SEARCH_DIR"/Xcode-26*.app 2>/dev/null | sort -V | tail -1 || true)
  if [[ -n "$CANDIDATE" ]]; then
    export DEVELOPER_DIR="$CANDIDATE/Contents/Developer"
    XCODE_MAJOR=$(xcode_major)
    echo "Selected $CANDIDATE via DEVELOPER_DIR (xcode-select default is older)"
  fi
fi

if [[ "${XCODE_MAJOR:-0}" -lt 26 ]]; then
  XCODE_VERSION_LINE=$(xcodebuild -version 2>/dev/null || true)
  XCODE_VERSION_LINE=${XCODE_VERSION_LINE%%$'\n'*}
  echo "Icon compilation skipped (requires Xcode 26+, found: ${XCODE_VERSION_LINE:-Xcode not found})"
  exit 0
fi

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
BUILD_DIR="$SCRIPT_DIR/.build"
ICONS_DIR="$SCRIPT_DIR/../src-tauri/icons"

xcodebuild \
  -project "$SCRIPT_DIR/icons-compiler.xcodeproj" \
  -target icons-compiler \
  -configuration Release \
  CONFIGURATION_BUILD_DIR="$BUILD_DIR/products" \
  BUILD_DIR="$BUILD_DIR" \
  build

RESOURCES="$BUILD_DIR/products/icons-compiler.framework/Versions/A/Resources"
cp "$RESOURCES/Assets.car" "$ICONS_DIR/Assets.car"
cp "$RESOURCES/crowbar.icns" "$ICONS_DIR/crowbar.icns"

echo "Icons compiled successfully"
