#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

repeats=${1:?usage: repeat.sh <count>}
require_count repeats "$repeats"
out=$(flows_out_dir)
bin="$out/crowbar"
flows_build "$bin"
failed=0
flows_suite "$bin" pr "" "$repeats" "$out" repeat || failed=1
report_outcome "$out" "$failed"
