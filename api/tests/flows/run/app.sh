#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

journeys=$(grep -lE '^surfaces: .*\bshell\b' "$api_root"/tests/flows/scenarios/*/UF-*.yaml | sed 's|.*/||; s|\.yaml$||' | sort | paste -sd, -)
[[ -n $journeys ]] || die "no scenario lists the shell surface"
app_root=$(cd "$api_root/../app" && pwd)
export CARGO_TARGET_DIR=${CARGO_TARGET_DIR:-$app_root/target}

flows_app_env "$CARGO_TARGET_DIR/debug/crowbar"

out=$(flows_out_dir)
bin="$out/crowbar"
flows_build "$bin"
flows_build_fakes "$out/fakes"
flows_build_panes
(cd "$app_root" && cargo build --locked -p crowbar --features automation)

export CROWBAR_FLOWS_IDS=$journeys
export CROWBAR_FLOWS_SMOKE=$journeys

failed=0
flows_suite "$bin" pr 1/1 1 "$out" app 45m || failed=1
cat "$out/app.log"
(cd "$api_root" && go run -tags noEmbed ./tests/flows/registry/junit/ran -report "$out/app.xml" -surface shell -journeys "$journeys") ||
	die "the app journeys did not all run: see $out"
report_outcome "$out" "$failed"
