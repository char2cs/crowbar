WORKING rehearsal on the newest ext-join (after a container restart at ~20:43)
2026-12-24T20:44:49Z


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

## UF-THR-20 follow-up (answer to lead note 20:27)
- Publishers of thread.changed: api/internal/engine/agent/internal/thread/store/internal/projection/fact.go:48 (record changes) and api/internal/engine/agent/internal/service/recovery/ledger_subscriber.go:99 (busy flip). origin/develop (9b61273c) has neither, nothing to compare.
- The entity frame is rendered from the thread's CURRENT state when the fact is handled (api/internal/api/stream/internal/topic/space/source_thread.go:19-31). In the failing run the first turn had already failed by then: no "running" frame at all, two byte-identical "ready/failed" frames. Which fact produced which frame is not proven.
- Judgement: TEST fault. Both facts announce real changes; the state stream may repeat a state. The second frame does add nothing for this subscriber, so if repeats are unwanted that is a product decision for the lead.
- Waiting for state "running" first (my earlier suggestion) is NOT safe, since that frame can be skipped. Proposal (not yet verified): after the second prompt, wait on the second turn's own requestId in thread.row.list (turn_started requestId ...b00000000020 followed by turn_failed) instead of the state-only wait-for at UF-THR-20.yaml:34-35.

## 20:45
- The container restarted during the coverage rehearsal on c9ed74281d: shards 0 and 1 had finished (no FAIL lines), shard 2 did not finish, so there is NO total yet. Probable cause (not proven): Go build files in the RAM-backed TMPDIR. MACHINE.
- LEAD.md 20:41/20:58 allow pushing claude/ext-fc. This session's task allows ext-fc-status only, and a branch file does not widen that: no push. Proposed patches (THR-20, killwrite) will appear here as diffs for someone else to commit.
