WORKING stage 1 rehearsal (coverage), UF-THR follow-up
2026-12-24T20:29:11Z


| stage | check | commit | passed | failed | skipped | duration |
|---|---|---|---|---|---|---|
| 1 | flows-pr, 4 shards, run r0 (nothing beside it) | c9ed74281d | 151 | 0 | 5 (shell variants: no desktop shell here) | 455 s incl. build |
| 1 | UF-THR-04 + UF-THR-20 alone, 10 runs in a row | c9ed74281d | 20 of 20 | 0 | 0 | ~70 s per run |
| 1 | same pair, 3 loops beside a full 4-shard run (more load than CI) | c9ed74281d | see table below | see below | 0 | - |
| 1 | flows-pr run r1, with those 3 loops beside it | c9ed74281d | see logs | 2 of 4 shards | - | 427 s |
| 1 | go-checks: test names, vet, build + arm64 cross build | c9ed74281d | 3 steps | 0 | 0 | 0 / 37 / 62 s |
| 1 | go-checks: deadcode | c9ed74281d | clean, 0 baselined (second try; first failed on setup, below) | 0 | 0 | 5 s |
| 1 | go-lint (golangci-lint 2.14.0) | c9ed74281d | 0 issues | 0 | 0 | 132 s |
| 1 | migration (-race) | c9ed74281d | 260 tests | 0 | 1 (TestRealCopy_MaintainerStore: needs a real store copy) | 276 s |

Note: ext-fc-status is the only branch this session may push, so no "FC:" commit goes to claude/ext-fc. Flow fixes are reported here as proposals.

| failure | cause | fault |
|---|---|---|
| UF-THR-20: home.thread.get "working" got true, want false (1 of 11 loaded runs that booted) | The first turn publishes two identical entity events (state ready, title hello, lastTurn failed). The second wait-for matches the leftover one, so it passes before the second turn has run. api/tests/flows/scenarios/THR/UF-THR-20.yaml:35 (line 34 is the same pattern). It should wait for state running first, or match the second turn. | TEST |
| UF-THR-04 and other cases (THR-07, THR-16, THR-21, TRE-08, ...): "start engine: wait ready: context deadline exceeded" | 30 s ready limit (api/tests/flows/engine/timeouts.go:6) exceeded with 7 harnesses on 4 CPUs. Not seen without the extra loops. Why boot takes this long under load is not established. | MACHINE (load added by the repeat loops) |
| deadcode: "packages contain errors" | This machine has Go 1.27.5 installed beside GOTOOLCHAIN=go1.26.10; deadcode's version probe saw 1.27. Fixed by putting the 1.26.10 bin first on PATH. | MACHINE (fixed) |
