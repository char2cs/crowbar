#!/usr/bin/env bash
set -euo pipefail

DEST="${1:?usage: gen-big-diff-fixture.sh <dest-dir> [smoke|full]}"
SCALE="${2:-smoke}"

case "$SCALE" in
  smoke)
    SCATTERED_FILES=30 ; DENSE_FILES=10  ; LINES=100
    HUGE_FILES=1       ; HUGE_LINES=2000 ; SHOTGUN_LINES=1500
    ;;
  full)
    SCATTERED_FILES=300 ; DENSE_FILES=100   ; LINES=1250
    HUGE_FILES=2        ; HUGE_LINES=420000 ; SHOTGUN_LINES=15000
    ;;
  *) echo "unknown scale: $SCALE (want smoke|full)" >&2; exit 2 ;;
esac

SCATTER_EVERY=10

if [ -e "$DEST" ] && [ -n "$(ls -A "$DEST" 2>/dev/null)" ]; then
  echo "refusing to generate into non-empty $DEST" >&2
  exit 1
fi

mkdir -p "$DEST"
cd "$DEST"

export GIT_AUTHOR_NAME=Perf GIT_AUTHOR_EMAIL=perf@example.com
export GIT_COMMITTER_NAME=Perf GIT_COMMITTER_EMAIL=perf@example.com
export GIT_AUTHOR_DATE='2026-01-01T00:00:00+00:00'
export GIT_COMMITTER_DATE='2026-01-01T00:00:00+00:00'

git init -q -b main
git config user.name Perf
git config user.email perf@example.com

gen_text() {
  mkdir -p "$(dirname "$1")"
  awk -v n="$2" -v s="$3" 'BEGIN{
    for (i = 1; i <= n; i++)
      printf "%s line %d token %d\n", s, i, (i * 2654435761 + length(s)) % 1000003
  }' > "$1"
}

gen_text_scattered() {
  mkdir -p "$(dirname "$1")"
  awk -v n="$2" -v b="$3" -v h="$4" -v e="$5" 'BEGIN{
    for (i = 1; i <= n; i++) {
      s = (i % e == 0) ? h : b
      printf "%s line %d token %d\n", s, i, (i * 2654435761 + length(s)) % 1000003
    }
  }' > "$1"
}

gen_binary() {
  mkdir -p "$(dirname "$1")"
  perl -e 'my $n = $ARGV[0]; print pack("C*", map { ($_ * 7 + 13) % 256 } 0 .. $n - 1);' "$2" > "$1"
}

echo "generating base tree (${SCATTERED_FILES} scattered + ${DENSE_FILES} dense x ${LINES} lines)..." >&2
for i in $(seq 1 "$SCATTERED_FILES"); do
  gen_text "src/scattered/pkg$((i % 20))/file$i.ts" "$LINES" "base$i"
done
for i in $(seq 1 "$DENSE_FILES"); do
  gen_text "src/dense/pkg$((i % 10))/file$i.ts" "$LINES" "base$i"
done
gen_text "src/shotgun/wide.ts" "$SHOTGUN_LINES" "base0"
gen_text "src/keep/untouched.ts" "$LINES" "stable"
gen_text "src/move/original-name.ts" "$LINES" "moved"
gen_text "src/gone/deleted.ts" "$LINES" "doomed"
gen_binary "assets/base.bin" 4096

git add -A
git commit -q -m "base: initial tree"

echo "generating branch diff..." >&2
git checkout -q -b perf/big-diff

for i in $(seq 1 "$SCATTERED_FILES"); do
  gen_text_scattered "src/scattered/pkg$((i % 20))/file$i.ts" \
    "$LINES" "base$i" "head$i" "$SCATTER_EVERY"
done

for i in $(seq 1 "$DENSE_FILES"); do
  gen_text "src/dense/pkg$((i % 10))/file$i.ts" "$LINES" "head$i"
done

gen_text_scattered "src/shotgun/wide.ts" \
  "$SHOTGUN_LINES" "base0" "head0" "$SCATTER_EVERY"

for i in $(seq 1 "$HUGE_FILES"); do
  gen_text "src/huge/monster$i.ts" "$HUGE_LINES" "huge$i"
done

mkdir -p src/minified
awk 'BEGIN{ for (i = 0; i < 40000; i++) printf "var a%d=%d;", i, i; printf "\n" }' \
  > src/minified/bundle.min.js

git mv src/move/original-name.ts src/move/renamed-name.ts
git rm -q src/gone/deleted.ts
gen_binary "assets/changed.bin" 8192

git add -A
git commit -q -m "head: large branch diff"

echo "fixture ready at $DEST (scale=$SCALE)" >&2
git diff --shortstat -M main >&2
printf 'hunks: %s\n' "$(git diff -M main -- | grep -c '^@@')" >&2
