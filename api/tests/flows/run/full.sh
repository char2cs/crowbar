#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

shards=${1:-1}
require_count shards "$shards"
out=$(flows_out_dir)
bin="$out/crowbar"
flows_build "$bin"
flows_build_fakes "$out/fakes"
flows_sharded "$bin" nightly "$shards" "$out" 45m
