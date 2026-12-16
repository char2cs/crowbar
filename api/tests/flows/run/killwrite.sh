#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

source_dir="$api_root/tests/extkit/testdata/workflow"
pack_script="$api_root/../extensions/git/scripts/pack.sh"
target=wasm32-wasip2

pack_workflow() {
	local src=$1 work=$2 out=$3
	local stage="$work/stage"
	rm -rf "$stage"
	mkdir -p "$stage"
	(cd "$src" && cargo build --release --target "$target" --target-dir "$work/target")
	cp "$work"/target/"$target"/release/*.wasm "$stage/extension.wasm"
	cp -R "$src/tools" "$src/events" "$src/ui" "$stage/"
	"$pack_script" "$src/crowbar.extension.yaml" "$stage" "$out" >/dev/null
}

bump_copy() {
	local dest=$1 version=$2 storage=$3
	cp -R "$source_dir" "$dest"
	sed -i -e "s/^version:.*/version: $version/" -e "s/^storage-version:.*/storage-version: $storage/" "$dest/crowbar.extension.yaml"
}

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
out=$(flows_out_dir)
bin="$out/crowbar"
flows_build "$bin"
packages="$work/packages"
pack_workflow "$source_dir" "$work/base" "$packages/base"
bump_copy "$work/update-src" 1.0.1 1
pack_workflow "$work/update-src" "$work/update" "$packages/update"
bump_copy "$work/migrate-src" 1.0.2 2
pack_workflow "$work/migrate-src" "$work/migrate" "$packages/migrate"
(
	cd "$api_root" &&
		CROWBAR_KILLWRITE_GATE=1 \
			CROWBAR_FLOWS_BIN="$bin" \
			CROWBAR_KILLWRITE_PACKAGE="$packages/base/workflow-1.0.0.crowbar-ext" \
			CROWBAR_KILLWRITE_UPDATE="$packages/update/workflow-1.0.1.crowbar-ext" \
			CROWBAR_KILLWRITE_MIGRATE="$packages/migrate/workflow-1.0.2.crowbar-ext" \
			CROWBAR_KILLWRITE_BRANCH_OUT_SCRIPT="$api_root/tests/flows/fixture/providers/claude-branch-out.yaml" \
			go test -tags testhooks,noEmbed,gitBundle -count=1 -timeout 30m ./tests/flows/killwrite/...
)
