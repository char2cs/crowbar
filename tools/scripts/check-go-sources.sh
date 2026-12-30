#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/../.."

awk '
  FNR == 1 { jobs = 0 }
  /^jobs:/ { jobs = 1; next }
  !jobs { next }
  /^  [A-Za-z0-9_-]+:/ { job = FILENAME " " $1; generated = 0; next }
  /uses: \.\/\.github\/actions\/(go-sources|extension-toolchain)$/ { generated = 1 }
  generated { next }
  /cd api([ ;&]|$)|make -C api |working-directory: api$|actions\/bundled-extensions$|packaging\/package\.sh|go (build|test|vet|run|list) .*(\.\/)?api\// {
    print job " line " FNR " works on api/ before ./.github/actions/go-sources or extension-toolchain"
    bad = 1
  }
  END { exit bad }
' .github/workflows/*.yml
