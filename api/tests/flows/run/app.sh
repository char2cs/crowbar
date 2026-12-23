#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

journeys=$(grep -lE '^surfaces: .*\bshell\b' "$api_root"/tests/flows/scenarios/*/UF-*.yaml | sed 's|.*/||; s|\.yaml$||' | sort | paste -sd, -)
[[ -n $journeys ]] || die "no scenario lists the shell surface"
app_root=$(cd "$api_root/../app" && pwd)
export CARGO_TARGET_DIR=${CARGO_TARGET_DIR:-$app_root/target}

tool_path() {
	command -v "$1" || die "the app journeys need $1 on PATH"
}

CROWBAR_FLOWS_XVFB=$(tool_path Xvfb)
CROWBAR_FLOWS_WM=$(tool_path "${CROWBAR_FLOWS_WM:-xfwm4}")
CROWBAR_FLOWS_XPROP=$(tool_path xprop)
CROWBAR_FLOWS_DBUS=$(tool_path dbus-daemon)
CROWBAR_FLOWS_XWD=$(tool_path xwd)
if [[ $(uname -s) == Linux ]]; then
	CROWBAR_FLOWS_KEYRING=$(tool_path gnome-keyring-daemon)
	CROWBAR_FLOWS_SECRET_TOOL=$(tool_path secret-tool)
	export CROWBAR_FLOWS_KEYRING CROWBAR_FLOWS_SECRET_TOOL
fi

out=$(flows_out_dir)
bin="$out/crowbar"
flows_build "$bin"
flows_build_fakes "$out/fakes"
(cd "$app_root/panes" && bun install --frozen-lockfile && bun run build:panes)
(cd "$app_root" && cargo build --locked -p crowbar --features automation)

export CROWBAR_FLOWS_XVFB CROWBAR_FLOWS_WM CROWBAR_FLOWS_XPROP CROWBAR_FLOWS_DBUS CROWBAR_FLOWS_XWD
export CROWBAR_FLOWS_SHELL="$CARGO_TARGET_DIR/debug/crowbar"
export CROWBAR_FLOWS_PANES_DIR="$app_root/panes/dist-panes"
export CROWBAR_FLOWS_IDS=$journeys
export CROWBAR_FLOWS_SMOKE=$journeys

failed=0
flows_suite "$bin" pr 1/1 1 "$out" app 45m || failed=1
cat "$out/app.log"
(cd "$api_root" && go run -tags noEmbed ./tests/flows/registry/junit/ran -report "$out/app.xml" -surface shell -journeys "$journeys") ||
	die "the app journeys did not all run: see $out"
report_outcome "$out" "$failed"
