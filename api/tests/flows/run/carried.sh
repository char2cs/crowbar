#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

repo_root=$(cd "$api_root/.." && pwd)
source_dir="$api_root/tests/extkit/testdata/board"
target=wasm32-wasip2
work=$(flows_out_dir)
store="$work/artifacts"

publish() {
	ARTIFACT_DIR="$store" "$repo_root/tools/scripts/artifact.sh" publish extension "$@"
}

build_engine() {
	local name=$1 version=$2 edit=$3
	local dir="$work/$name" sha
	mkdir -p "$dir/stage"
	sed -e "s/^version:.*/version: $version/" -e "$edit" "$source_dir/crowbar.extension.yaml" >"$dir/manifest.yaml"
	cp "$work"/target/"$target"/release/*.wasm "$dir/stage/extension.wasm"
	cp -R "$source_dir/tools" "$source_dir/events" "$source_dir/ui" "$dir/stage/"
	ARTIFACT_DIR="$store" "$repo_root/extensions/git/scripts/pack.sh" "$dir/manifest.yaml" "$dir/stage" "$dir/package" >/dev/null
	sha=$(publish board "$version" "$dir/package/board-$version.crowbar-ext")
	{
		cat "$work/git.lock"
		printf 'board off %s %s\n' "$version" "$sha"
	} >"$dir/bundled-extensions.lock"
	(cd "$api_root" && make bundle-git BUNDLE_LOCK="$dir/bundled-extensions.lock" BUNDLE_DIR="$store" &&
		go build -tags testhooks,noEmbed,gitBundle -o "$dir/crowbar" ./cmd/crowbar)
}

make -C "$repo_root/extensions/git" pack PUBLISH_DIR="$store" >&2
git_version=$(sed -n 's/^version:[[:space:]]*\([^[:space:]#]*\).*/\1/p' "$repo_root/extensions/git/crowbar.extension.yaml")
sha=$(publish git "$git_version" "${ARTIFACT_DIR:-$repo_root/.artifacts}/.work/git/package/git-$git_version.crowbar-ext")
printf 'git on %s %s\n' "$git_version" "$sha" >"$work/git.lock"
(cd "$api_root" && make generate)
(cd "$source_dir" && cargo build --release --target "$target" --target-dir "$work/target")
build_engine first 1.0.0 's/^$//'
build_engine update 1.0.1 's/^$//'
build_engine widened 1.0.2 's/net: \[example\.test\]/net: [example.test, more.test]/'
(
	cd "$api_root" &&
		CROWBAR_CARRIED_FIRST="$work/first/crowbar" \
			CROWBAR_CARRIED_UPDATE="$work/update/crowbar" \
			CROWBAR_CARRIED_WIDENED="$work/widened/crowbar" \
			go test -tags noEmbed -count=1 -timeout 10m -v ./tests/flows/carried/
)
