#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

bin=$1
package=$2
app=${3:-${CROWBAR_FLOWS_SHELL:-}}
out=$(flows_out_dir)
(cd "$api_root" && make generate >&2)
flows_build_fakes "$out/fakes"
if [[ -n $app ]]; then
	flows_app_env "$app"
	flows_build_panes >&2
fi

export CROWBAR_BUDGET_DEDICATED=1
export CROWBAR_FLOWS_BIN=$bin
export CROWBAR_BUDGET_PACKAGE=$package
status=0
(cd "$api_root" && go test -tags noEmbed -count=1 -timeout 60m -v -run '^TestBudgets$' ./tests/flows/budget/) || status=$?
if [[ -z $app ]]; then
	echo "flows: 'action to chat shown' was NOT measured: no desktop app binary was given (APP=<automation build>)" >&2
fi
exit "$status"
