#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

bin=$1
package=$2
out=$(flows_out_dir)
(cd "$api_root" && make generate >&2)
flows_build_fakes "$out/fakes"

export CROWBAR_BUDGET_DEDICATED=1
export CROWBAR_FLOWS_BIN=$bin
export CROWBAR_BUDGET_PACKAGE=$package
cd "$api_root" && go test -tags noEmbed -count=1 -timeout 60m -v -run '^TestBudgets$' ./tests/flows/budget/
