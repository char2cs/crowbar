#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

credentials=${1:?usage: real.sh <isolated credential home> [shards]}
shards=${2:-1}
require_count shards "$shards"
[[ -d $credentials ]] || die "credential home is not a directory: $credentials"
(cd "$api_root" && go run ./tests/flows/real/cmd/preflight "$credentials") || exit $?
out=$(flows_out_dir)
bin="$out/crowbar"
flows_build "$bin"
GOCACHE=$(go env GOCACHE) GOMODCACHE=$(go env GOMODCACHE)
export GOCACHE GOMODCACHE
export HOME=$credentials
export CROWBAR_FLOWS_TAGS=@real
flows_sharded "$bin" nightly "$shards" "$out" 45m
