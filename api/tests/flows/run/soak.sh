#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

duration=${1:-}
backstop=${2:-}
[[ $duration =~ ^[1-9][0-9]*[smh]$ ]] || die "duration must look like 30s, 15m or 8h, got '$duration'"
[[ $backstop =~ ^[1-9][0-9]*[smh]$ ]] || die "backstop must look like 10m or 9h, got '$backstop'"
out=$(flows_out_dir)
bin="$out/crowbar"
flows_build "$bin"
flows_build_fakes "$out/fakes"
cd "$api_root"
CROWBAR_FLOWS_BIN="$bin" CROWBAR_SOAK_DURATION="$duration" \
	go test -tags noEmbed -count=1 -timeout "$backstop" -artifacts -outputdir "$out" -run '^TestSoak$' ./tests/flows/soak/...
