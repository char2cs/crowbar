#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

package=${1:-}
update=${2:-}
migrate=${3:-}
script=${4:-}
[[ -n $package && -n $update && -n $migrate && -n $script ]] ||
	die "usage: killwrite.sh <package> <update package> <migrate package> <branch-out script>"
out=$(flows_out_dir)
bin="$out/crowbar"
flows_build "$bin"
(
	cd "$api_root" &&
		CROWBAR_KILLWRITE_GATE=1 \
			CROWBAR_FLOWS_BIN="$bin" \
			CROWBAR_KILLWRITE_PACKAGE="$(realpath "$package")" \
			CROWBAR_KILLWRITE_UPDATE="$(realpath "$update")" \
			CROWBAR_KILLWRITE_MIGRATE="$(realpath "$migrate")" \
			CROWBAR_KILLWRITE_BRANCH_OUT_SCRIPT="$(realpath "$script")" \
			go test -tags testhooks,noEmbed,gitBundle -count=1 -timeout 30m ./tests/flows/killwrite/...
)
