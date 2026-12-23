#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/../.."

awk '
  function report() {
    if (job != "" && go && !tool && !generates) {
      print job " sets up Go without ./.github/actions/go-sources or extension-toolchain"
      bad = 1
    }
    job = ""
    go = tool = generates = 0
  }
  FNR == 1 { report(); jobs = 0 }
  /^jobs:/ { jobs = 1; next }
  jobs && /^  [A-Za-z0-9_-]+:/ { report(); job = FILENAME " " $1; next }
  /uses: actions\/setup-go@/ { go = 1 }
  /cache-dependency-path: tools\/rabbyte\/go\.mod$/ { tool = 1 }
  /uses: \.\/\.github\/actions\/(go-sources|extension-toolchain)$/ { generates = 1 }
  END { report(); exit bad }
' .github/workflows/*.yml
