#!/usr/bin/env bash
set -euo pipefail

pages=${1:?check-pages.sh <folder with the pages>}
missing=0
for page in chat editor console; do
  [[ -f $pages/$page/index.html ]] && continue
  echo "$page/index.html is missing in $pages; build the pages with 'make -C app/mobile pages'" >&2
  missing=1
done
exit "$missing"
