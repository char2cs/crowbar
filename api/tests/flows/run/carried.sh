#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

repo_root=$(cd "$api_root/.." && pwd)
source_dir="$api_root/tests/extkit/testdata/board"
target=wasm32-wasip2
work=$(flows_out_dir)
store="$work/artifacts"
bundle="$repo_root/tools/scripts/bundle.sh"

build_engine() {
	local name=$1 version=$2 edit=$3
	local dir="$work/$name"
	mkdir -p "$dir/stage"
	sed -e "s/^version:.*/version: $version/" -e "$edit" "$source_dir/crowbar.extension.yaml" >"$dir/manifest.yaml"
	cp "$work"/target/"$target"/release/*.wasm "$dir/stage/extension.wasm"
	cp -R "$source_dir/tools" "$source_dir/events" "$source_dir/ui" "$dir/stage/"
	ARTIFACT_DIR="$store" "$repo_root/extensions/git/scripts/pack.sh" "$dir/manifest.yaml" "$dir/stage" "$dir/package" >/dev/null
	{
		cat "$store/bundled-extensions.lock"
		echo 'board off - -'
	} >"$dir/bundled-extensions.lock"
	ARTIFACT_DIR="$store" bash "$bundle" pin "$dir/bundled-extensions.lock" board "$version" "$dir/package/board-$version.crowbar-ext"
	(cd "$api_root" && make bundle BUNDLE_LOCK="$dir/bundled-extensions.lock" BUNDLE_DIR="$store" &&
		go build -tags testhooks,noEmbed,bundle -o "$dir/crowbar" ./cmd/crowbar)
}

bash "$bundle" local "$api_root/bundled-extensions.lock" "$store" >&2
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
