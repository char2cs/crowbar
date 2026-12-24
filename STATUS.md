QUESTION push the 3-line test-rig fix for fake/codex/wire? (confirmed, not pushed because of the 19:35 rule); meanwhile: waiting for ext verify, then chatledger/read per test
2026-12-24 19:55 UTC
FAILING GO TEST: package api/tests/flows/fake/codex/wire, TestCallsRouteEachAnswerToItsRequest, "testing.go:1464: TempDir RemoveAll cleanup: unlinkat /tmp/TestCallsRouteEachAnswerToItsRequest3341949572: directory not empty", no race report, no test assertion failed

CAUSE: TEST fault (not product, not machine). api/tests/flows/fake/codex/internal/testkit/rig.go:74-81: the cleanup cancels the server but does not wait for Serve to return, so a turn can still write its session file while TempDir is removed. -count=20 -race with tinygo tests running beside it: 4 of 20 fail. With the fix (temporary, reverted): 200 of 200 pass. Fix: `stopped := make(chan struct{})` before the `go func` at line 74, `defer close(stopped)` first inside it, `<-stopped` after `inWriter.Close()` in the cleanup. Same code on enhancement/extension-system, not from the join.

BUILD FIXED 4549dbeba (same Go change as b11b088775, which is merged)

Branch claude/ext-jc at 8c962614a (all fixes pushed). claude/ext-join has moved on since (af, sh); not merged, waiting for the final commit.

| check | result | count | duration |
|---|---|---|---|
| wire-check, check-ts-rules, check-rust-rules, check-cycles | pass | 27 crates for cycles | |
| rabbyte comments / go / tree | pass | 621 folders | |
| rabbyte folders | 4 flagged at first run; see table below | | |
| check-standards --changed origin/develop | open: app/panes findings are unit WB's; other findings fixed; not rerun whole | | |
| cargo fmt / clippy / machete | pass | | |
| cargo test (all features) | pass | 5158 passed, 0 failed | 2779s incl. compile, loaded |
| GUI tests (Xvfb + openbox) | pass | 101 passed, 0 failed | 30s |
| clippy platform for aarch64-apple-darwin | pass (type check only) | | 205s |
| go build+vet (3 tag sets), deadcode, flows lint, golangci-lint (changed api packages) | pass | 0 issues, deadcode clean | |
| go test -race (api) | FAIL (1 test) | 1201 packages ok, 1 failed, 225 without tests | 3517s, loaded |
| extension build / ui typecheck / lint / knip / test / prettier (without dist/) | pass on 6edc40c17 | | |
| extension golangci-lint | 5 findings, all in ui/node_modules | | |
| extension verify on the merged join | running (wasm tests) | | |
| extension rerun of ui checks and ui-lock-verify on the merged join | not run yet | | |
| panes tsc / eslint / prettier / knip / doctor / build + budget | pass (before the later merges) | | |
| panes coverage | not finished; moved to unit WB | 6 load failures, 98/98 pass when the 5 files run alone | |
| flows-pr, UF-THR-04/20 | not run; moved to unit FC | | |

| what | cause | join or one side | fix commit | state |
|---|---|---|---|---|
| extensions/git did not compile | detachedRefusal declared twice | join | 6edc40c17 | fixed |
| make verify stops at test-lists | folder/record in no list | one side (base) | d23b7b6df | fixed |
| folder rule flags gradient/themepicker | external crates not in that rule's list | one side (base) | 2ee5667b3 | fixed (lead 18:42) |
| check-standards nogit: legacyhome/records.go RepoID | field name | one side (HX) | d2eb77b78 | fixed |
| folders: platform/tests checked alone | one test file in tests/ | one side (base) | 4acf65dba | fixed; MUST be compiled and run on a Mac |
| TestCallsRouteEachAnswerToItsRequest (tests/flows/fake/codex/wire, shard 2): TempDir not empty | testkit/rig.go:79 cleanup cancels the server but does not wait for Serve to return, so a play can still write a session file while TempDir is removed (confirmed, see top) | one side (test fixture) | | OPEN, fix ready, not pushed |
| Go CI shard 0 running >50 min | not reproduced. Under load ~24 without -coverpkg: chatledger/read 418s (shard 0), chatledger 153s (0), extension/runtime 122s (0); tests/extkit 564s (shard 1) is near the 10 min limit | | | OPEN |
