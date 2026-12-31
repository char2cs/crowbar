#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
repo=$(git -C "$here" rev-parse --show-toplevel)
image=${RIG_IMAGE:-crowbar-novnc-shell:latest}
builder=${RIG_BUILDER_IMAGE:-desksplit-rust:latest}
work=$(mktemp -d "${TMPDIR:-/tmp}/crowbar-rig.XXXXXX")
compiled=
cleanup() {
  if [[ -n $compiled ]]; then
    docker run --rm -v "$work:/w" alpine rm -rf /w/branch /w/cache >/dev/null 2>&1 || true
    docker exec crowbar-build rm -rf /tmp/rig-target >/dev/null 2>&1 || true
  fi
  rm -rf "$work"
}
trap cleanup EXIT

compile() {
  local out=$work/stage
  compiled=1
  mkdir -p "$work"/{branch,stage} "$work"/cache/{gomod,gocache,bun}
  git -C "$repo" archive HEAD api app/panes | tar -x -C "$work/branch"
  docker run --rm --user 1000:1000 -e HOME=/home/dev \
    -v "$work:/rig" \
    -v "$work/cache/gomod:/home/dev/go/pkg/mod" -v "$work/cache/gocache:/home/dev/.cache/go-build" \
    -v "$work/cache/bun:/home/dev/.bun/install/cache" \
    --entrypoint bash "$builder" -lc '
set -euo pipefail
cd /rig/branch/api
export CGO_ENABLED=0
go build -tags noEmbed -o /rig/stage/crowbar-api ./cmd/crowbar
cd /rig/branch/app/panes
bun install --frozen-lockfile && bun run build:panes && cp -r dist-panes /rig/stage/panes'
  "$repo/tools/scripts/rbuild.sh" env CARGO_TARGET_DIR=/tmp/rig-target \
    cargo build --release -p crowbar --bin crowbar
  docker cp crowbar-build:/tmp/rig-target/release/crowbar "$out/crowbar"
}

if [[ ${1:-} == --stage ]]; then
  stage=$(cd "${2:?--stage <dir>}" && pwd)
else
  compile
  stage=$work/stage
fi
ctx=$work/context
mkdir -p "$ctx/stage"
cp -r "$here"/{Dockerfile,entrypoint.sh,index.html,rig,agent,forge,seed} "$ctx"/
cp -r "$stage"/{crowbar,crowbar-api,panes} "$ctx/stage"/
docker build -t "$image" "$ctx"
