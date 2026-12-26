set -euo pipefail

flows_run_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
api_root=$(cd "$flows_run_dir/../../.." && pwd)

die() {
	echo "flows: $*" >&2
	exit 2
}

require_count() {
	local name=$1 value=$2
	[[ $value =~ ^[1-9][0-9]*$ ]] || die "$name must be a positive integer, got '$value'"
}

require_volume_support() {
	[[ $(uname -s) == Linux ]] || return 0
	local -a missing=()
	[[ $(id -u) == 0 ]] || missing+=("root (the disk-full cases mount a tmpfs)")
	[[ -c /dev/fuse && -r /dev/fuse && -w /dev/fuse ]] || missing+=("a readable and writable /dev/fuse (the slow-fs cases)")
	command -v fusermount3 >/dev/null || command -v fusermount >/dev/null || missing+=("fusermount from the fuse3 package (the slow-fs cases)")
	((${#missing[@]} == 0)) && return 0
	local IFS=';'
	die "this machine cannot run every case, missing: ${missing[*]}"
}

flows_out_dir() {
	local out=${FLOWS_OUT:-}
	if [[ -z $out ]]; then
		out=$(mktemp -d)
	fi
	mkdir -p "$out"
	echo "$out"
}

flows_bundle_lock() {
	local lock=$1 repo_root version package sha
	repo_root=$(cd "$api_root/.." && pwd)
	make -C "$repo_root/extensions/git" pack >&2
	version=$(sed -n 's/^version:[[:space:]]*\([^[:space:]#]*\).*/\1/p' "$repo_root/extensions/git/crowbar.extension.yaml")
	package="${ARTIFACT_DIR:-$repo_root/.artifacts}/.work/git/package/git-$version.crowbar-ext"
	sha=$("$repo_root/tools/scripts/artifact.sh" publish extension git "$version" "$package")
	printf 'name=git\nversion=%s\nsha256=%s\n' "$version" "$sha" >"$lock"
}

flows_build() {
	local bin=$1 lock
	lock="$(dirname "$bin")/bundled-extensions.lock"
	flows_bundle_lock "$lock"
	(cd "$api_root" && make generate bundle-git BUNDLE_LOCK="$lock" && go build -tags testhooks,noEmbed,gitBundle -o "$bin" ./cmd/crowbar)
}

flows_build_fakes() {
	local dir=$1 name
	mkdir -p "$dir"
	for name in claude codex hermes; do
		(cd "$api_root" && go build -tags noEmbed -o "$dir/$name" "./tests/flows/fake/$name$(fake_main_dir "$name")")
	done
	export CROWBAR_FLOWS_FAKES=$dir
}

fake_main_dir() {
	[[ $1 == claude ]] || echo /cmd
}

flows_suite() {
	local bin=$1 mode=$2 shard=$3 repeat=$4 out=$5 name=$6 backstop=$7
	(
		cd "$api_root" &&
			CROWBAR_FLOWS_BIN="$bin" \
				CROWBAR_FLOWS_MODE="$mode" \
				CROWBAR_FLOWS_SHARD="$shard" \
				CROWBAR_FLOWS_REPEAT="$repeat" \
				CROWBAR_FLOWS_JUNIT="$out/$name.xml" \
				CROWBAR_FLOWS_ARTIFACTS="$out/$name-artifacts" \
				go test -count=1 -timeout "$backstop" -run '^TestFlows$' ./tests/flows
	) >"$out/$name.log" 2>&1
}

export_smoke() {
	local smoke=${1:-}
	if [[ -n $smoke ]]; then
		export CROWBAR_FLOWS_SMOKE=$smoke
	fi
}

flows_sharded() {
	local bin=$1 mode=$2 shards=$3 out=$4 backstop=$5
	local index failed=0
	local -a pids=()
	for ((index = 1; index <= shards; index++)); do
		flows_suite "$bin" "$mode" "$index/$shards" 1 "$out" "shard-$index" "$backstop" &
		pids+=("$!")
	done
	for pid in "${pids[@]}"; do
		wait "$pid" || failed=1
	done
	report_outcome "$out" "$failed"
}

failed_cases() {
	awk -v keep="$2" '
		function flush(i) {
			if (header == "") return
			print header
			for (i = (count > keep ? count - keep : 0); i < count; i++) print body[i]
			header = ""
		}
		/^ +[a-z_]+_test\.go:[0-9]+: UF-/ { flush(); header = $0; count = 0; depth = match($0, /[^ ]/); next }
		header != "" && (/^ *$/ || match($0, /[^ ]/) > depth) { body[count++] = $0; next }
		{ flush() }
		END { flush() }
	' "$1"
}

print_failures() {
	local out=$1 log cases ids=""
	for log in "$out"/*.log; do
		[[ -f $log ]] || continue
		grep -q '^ok[[:space:]]' "$log" && continue
		echo "flows: last lines of what failed in ${log##*/}:"
		cases=$(failed_cases "$log" 15)
		if [[ -z $cases ]]; then
			tail -n 40 "$log"
			continue
		fi
		echo "$cases"
		ids+=$(sed -nE 's/^ +[a-z_]+_test\.go:[0-9]+: (UF-[^ ]+ [^ :]+):.*/  \1/p' <<<"$cases")$'\n'
	done
	[[ -n $ids ]] || return 0
	echo "flows: failed cases:"
	printf '%s' "$ids" | grep . | sort -u
}

report_outcome() {
	local out=$1 failed=$2
	echo "flows: reports and logs in $out"
	if ((failed)); then
		print_failures "$out" >&2
		echo "flows: FAILED" >&2
		exit 1
	fi
	echo "flows: passed"
}

flows_tool() {
	command -v "$1" || die "the app journeys need $1 on PATH"
}

flows_app_env() {
	local app_root
	app_root=$(cd "$api_root/../app" && pwd)
	CROWBAR_FLOWS_XVFB=$(flows_tool Xvfb)
	CROWBAR_FLOWS_WM=$(flows_tool "${CROWBAR_FLOWS_WM:-xfwm4}")
	CROWBAR_FLOWS_XPROP=$(flows_tool xprop)
	CROWBAR_FLOWS_DBUS=$(flows_tool dbus-daemon)
	CROWBAR_FLOWS_XWD=$(flows_tool xwd)
	CROWBAR_FLOWS_SHELL=$1
	CROWBAR_FLOWS_PANES_DIR="$app_root/panes/dist-panes"
	export CROWBAR_FLOWS_XVFB CROWBAR_FLOWS_WM CROWBAR_FLOWS_XPROP CROWBAR_FLOWS_DBUS CROWBAR_FLOWS_XWD
	export CROWBAR_FLOWS_SHELL CROWBAR_FLOWS_PANES_DIR
}

flows_build_panes() {
	(cd "$api_root/../app/panes" && bun install --frozen-lockfile && bun run build:panes)
}
