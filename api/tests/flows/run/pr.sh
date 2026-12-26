#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

shards=${1:-4}
smoke=${2:-}
require_count shards "$shards"
export_smoke "$smoke"
out=$(flows_out_dir)
bin="$out/crowbar"
flows_build "$bin"
flows_build_fakes "$out/fakes"
flows_sharded "$bin" pr "$shards" "$out" 15m
