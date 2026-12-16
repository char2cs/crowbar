#!/usr/bin/env bash
set -euo pipefail

repo_token='@EXTKIT_REPO@'
default_branch=main
author_name=extkit
author_email=extkit@crowbar.invalid

usage() {
  echo "usage: extkit-subject.sh <template> <repo-dir> <out-file>"
  exit 2
}

repo_git() {
  git -C "$repo" -c user.name="$author_name" -c user.email="$author_email" -c commit.gpgsign=false "$@"
}

build_repo() {
  [[ -d "$repo/.git" ]] && return 0
  mkdir -p "$repo"
  git init --quiet --initial-branch="$default_branch" "$repo"
  printf 'extkit\n' >"$repo/README.md"
  repo_git add README.md
  repo_git commit --quiet --message "extkit: initial commit"
}

render() {
  local escaped
  escaped=$(printf '%s' "$repo" | sed 's/[\\|&]/\\&/g')
  sed "s|$repo_token|$escaped|g" "$template" >"$out"
}

[[ $# -eq 3 ]] || usage
template=$1
repo=$2
out=$3
[[ -f "$template" ]] || { echo "extkit-subject: no template $template" >&2; exit 1; }
mkdir -p "$(dirname "$out")"
build_repo
render
