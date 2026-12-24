QUESTION rabbyte folders rule 15 fails on 4 folders that are identical on enhancement/extension-system (not from the join): restructure them here, or leave them?
2026-12-24 18:45 UTC

| check | result | count | duration |
|---|---|---|---|
| wire-check | pass | | 0s |
| check-ts-rules | pass | | 76s |
| check-rust-rules | pass | | 122s |
| check-cycles (changed crates) | pass | 27 crates | |
| rabbyte comments / go / tree | pass | 621 folders | |
| rabbyte folders | fail | 4 of 621 | |
| cargo fmt | pass | | 5s |
| panes tsc / eslint / prettier / knip | pass | | 61s / 54s / 57s / 11s |
| panes lint:doctor | pass | | 99s |
| panes build + bundle budget | pass | | 81s |
| extension build | pass after fix | | 157s |
| extension ui typecheck / lint / knip | pass | | |
| everything else | running or not run yet | | |

| what | cause | join or one side | fix commit | state |
|---|---|---|---|---|
| extensions/git did not compile: detachedRefusal declared twice | two fixes for merging into a parent on no branch | join | 6edc40c17 | fixed, verify rerunning |
| make verify stops at test-lists (folder/record in no list) | test added without a list entry | one side (base, 9f37febe8) | d23b7b6df | fixed, verify rerunning |
| rabbyte folders: gradient/src/test_support, gradient/src/theme/preset, themepicker/src/palette/look, platform/tests | single source file in a folder | one side (base) | | open, see first line |
| panes test: agent-chat-pane "clears the reviving signpost" | not examined yet; machine was heavily loaded | unknown | | to examine |
