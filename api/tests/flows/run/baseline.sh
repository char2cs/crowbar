#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

bin=${1:?usage: baseline.sh <develop crowbar binary> [shards]}
shards=${2:-1}
require_count shards "$shards"
[[ -x $bin ]] || die "baseline binary is not executable: $bin"
out=$(flows_out_dir)
flows_build_fakes "$out/fakes"
CROWBAR_FLOWS_API=v0 flows_sharded "$bin" nightly "$shards" "$out" 45m
