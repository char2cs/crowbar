#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

source_dir="$api_root/tests/extkit/testdata/workflow"
pack_script="$api_root/../extensions/git/scripts/pack.sh"
target=wasm32-wasip2

repo_root=$(cd "$api_root/.." && pwd)
git_manifest="$repo_root/extensions/git/crowbar.extension.yaml"
artifact="$repo_root/tools/scripts/artifact.sh"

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

build_engine() {
	local bin=$1 lock=$2 version package sha
	version=$(sed -n 's/^version:[[:space:]]*\([^[:space:]#]*\).*/\1/p' "$git_manifest")
	package="${ARTIFACT_DIR:-$repo_root/.artifacts}/.work/git/package/git-$version.crowbar-ext"
	[[ -f $package ]] || die "pack the git extension first: make -C extensions/git pack"
	sha=$("$artifact" publish extension git "$version" "$package")
	printf 'name=git\nversion=%s\nsha256=%s\n' "$version" "$sha" >"$lock"
	(cd "$api_root" && make bundle-git BUNDLE_LOCK="$lock" && go generate ./... && go build -tags testhooks,noEmbed,gitBundle -o "$bin" ./cmd/crowbar)
}

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
out=$(flows_out_dir)
bin="$out/crowbar"
build_engine "$bin" "$work/bundled-extensions.lock"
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
