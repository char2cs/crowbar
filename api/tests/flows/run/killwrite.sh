#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

source_dir="$api_root/tests/extkit/testdata/workflow"
pack_script="$api_root/../extensions/git/scripts/pack.sh"
target=wasm32-wasip2

pack_workflow() {
	local manifest=$1 work=$2 out=$3
	local stage="$work/stage"
	rm -rf "$stage"
	mkdir -p "$stage"
	(cd "$source_dir" && cargo build --release --target "$target" --target-dir "$work/target")
	cp "$work"/target/"$target"/release/*.wasm "$stage/extension.wasm"
	cp -R "$source_dir/tools" "$source_dir/events" "$source_dir/ui" "$stage/"
	ARTIFACT_DIR="$work/artifacts" "$pack_script" "$manifest" "$stage" "$out" >/dev/null
}

bump_manifest() {
	local dest=$1 version=$2 storage=$3
	sed -e "s/^version:.*/version: $version/" -e "s/^storage-version:.*/storage-version: $storage/" "$source_dir/crowbar.extension.yaml" >"$dest"
}

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
bin="$work/crowbar"
flows_build "$bin"
flows_build_fakes "$work/fakes"
packages="$work/packages"
pack_workflow "$source_dir/crowbar.extension.yaml" "$work/base" "$packages/base"
bump_manifest "$work/update.yaml" 1.0.1 1
pack_workflow "$work/update.yaml" "$work/update" "$packages/update"
bump_manifest "$work/migrate.yaml" 1.0.2 2
pack_workflow "$work/migrate.yaml" "$work/migrate" "$packages/migrate"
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
