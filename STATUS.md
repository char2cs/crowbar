WORKING rust tests, then Go shard 0 (lead 19:20); flows-pr will NOT fit before 20:00
2026-12-24 19:40 UTC
BUILD FIXED 4549dbeba (same Go change as b11b088775, which is merged)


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
| extension ui test / prettier (without dist/) | pass | | 421s |
| extension golangci-lint | pass (5 findings, all in ui/node_modules/flatted) | | |
| go build+vet noEmbed, noEmbed,testhooks | pass | | |
| rabbyte unit tests | pass | | |
| cargo clippy (linux, all features) | pass | | 1715s |
| clippy platform for aarch64-apple-darwin, all targets, appkit-probe | pass (type check only) | | 205s |
| go build+vet noEmbed,roundtrip | pass | | |
| go test -race (api) | running, no failure so far; slowest (machine load ~24): chatledger/read 418s (shard 0), chatledger 153s (0), api/internal 142s, engine/agent 130s, extension/runtime 122s (0), bus/internal/log 90s | | |
| cargo test, GUI tests, extension verify (rerun on the newly merged join) | running
| panes coverage | not finished: 6 failures in a run under load ~24, stopped | | |
| flows-pr, UF-THR-04/20 causes | NOT RUN, no time | | | |

| what | cause | join or one side | fix commit | state |
|---|---|---|---|---|
| extensions/git did not compile: detachedRefusal declared twice | two fixes for merging into a parent on no branch | join | 6edc40c17 | fixed, build passes |
| make verify stops at test-lists (folder/record in no list) | test added without a list entry | one side (base, 9f37febe8) | d23b7b6df | fixed, build passes |
| rabbyte folders: gradient/src/test_support, gradient/src/theme/preset, themepicker/src/palette/look, platform/tests | single source file in a folder | one side (base) | | gradient/themepicker fixed 2ee5667b3 (lead 18:42); platform/tests only shows when the folder is checked alone, not in check-standards |
| panes test: agent-chat-pane "clears the reviving signpost" | not examined yet; machine was heavily loaded | unknown | | to examine |
| check-standards: nogit, legacyhome/records.go RepoID | field name from HX | one side (HX) | see branch tip | fixed |
| check-standards: nogit findings under app/panes/src | assigned to unit WB (lead 18:40) | | | not touched |
| rabbyte folders: platform/tests (checked alone) | one test file in tests/ | one side (base) | see branch tip | fixed: tests/macos.rs + autotests=false; MUST be compiled and run on a Mac. The lead-suggested tests/platform/ layout fails check-rust-rules [test-orphan] |
