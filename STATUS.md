QUESTION UF-TRE-15 x60 on a1748a2b1 (with af3a50f3ae): 0 stuck "Moving", but 3 failures of another kind: the drag moved nothing (step 19, target row never expands). Heap: no growth so far. Should I fix the flow, or does someone own shell drag?
2026-12-24T21:25:02Z
Open: UF-TRE-15 stuck "Moving" (product, unit MV; repeat 60x when its fix is joined) and the UF-CMP-03 stash-restore step (no way for a flow to make an unsent send). Staying awake for the COMMIT note.

| flow | surface | result | cause | wrong | fix |
|---|---|---|---|---|---|
| UF-ONB-01 | api, shell | pass | secret probe failed extension.list | product | edfaba914 (base) |
| UF-EXT-03, 04, 07 | shell | pass | same, proven | product | edfaba914 (base) |
| UF-SET-03, 06 | shell | pass | same, proven | product | edfaba914 (base) |
| UF-GIT-23 | shell, pane | pass | same, proven | product | edfaba914 (base) |
| UF-WIN-03 | shell | pass | same, proven | product | edfaba914 (base) |
| UF-REV-01 | shell, pane | pass | same, proven | product | edfaba914 (base) |
| UF-EXT-08 | shell | pass | same, proven | product | edfaba914 (base) |
| UF-CMP-03 | shell, pane | pass | flow used mod+s to stash, removed on purpose by 671093800 | flow | 8d155ce44 |
| UF-EXT-05 | api, cli, shell | pass, both keyrings | uninstall purged secrets through an unopenable keyring | product | E3 c12e959050 (in join) |
| UF-TRE-15 | shell | 2 faults; flow fixed, product OPEN | (1) flow posted the move the drag was already making: 403 busy. (2) product: folder left busy after the move, see line 1 | flow + product | 1d825eec2 (flow only) |
| UF-THR-10, 25, UF-WIN-01, 05 | shell | pass | title no longer keeps the heading mark (6913ffc188) | flow | 11837bec1b |
| UF-CMP-03 stash restore | shell, pane | OPEN | a send the daemon refuses is recorded with Retry/Edit, not stashed; engine-error faults only the hooks socket (hook/internal/proxy/proxy.go:57), so app sends cannot be failed by a flow. Restore from + stays covered by unit tests only | flow/harness | not done |

## UF-TRE-15 stuck row, failing run (times 20:40:44.x, from engine.log)
Row writes are not logged, so the last writer is inferred from timing, not proven.
- .160-.238 trace d4cf15b2: a status refresh walks repo, feature-a (.180-.204), feature-b (.208-.231), ends with `worktree list` at .238
- .209 trace 4HLQ7JAR (the move, the drag's request) starts: `worktree list`
- .218-.233 move: tip of feature-b, merge-base, unmerged check in feature-a
- .238 move: `rebase --onto` in feature-a, exit 0
- .244 move: "ready folders: write feature-a.1: conflict", row stays busy
- between .238 and .244 the move itself also writes the row (Move to the new parent, reparenter.go:152), then release reads and writes it again
- likely other writer: d4cf15b2 publishing its refreshed rows as it ends (.238)
- .345 onward: later refreshes see feature-a under feature/b; none clears busy
- stream.jsonl carries no git.reparent operation and no folder row events

## Heap growth (my run: 10x pace, 40 min, soak started about 20:59 UTC, profiles after GC)
First answer, minute 15:
- live heap in the pprof heap profile: 25.9 MB (min 5), 20.3 (10), 24.3 (15). No growth; the 15 minus 5 diff is -1.6 MB and no call site grew more than 0.51 MB.
- goroutines: 182, 179, 177. No new stacks of note.
- largest holders at min 15: ansi.Parser.SetDataSize 4.0 MB (terminal screens), wazero/wacogo (extension runtime) about 7 MB, core/logring 1.5 MB.
- MemStats HeapAlloc (54, 35, 54 MB) is noisier than the profile: it is read after the profiles are written.
- TRE-15 x60 on a1748a2b1 (contains af3a50f3ae) is running beside it, 3 at a time.

## UF-TRE-15 x60 after the fix (3 at a time, soak running beside)
- 57 pass, 3 fail (runs 2, 14, 30). No "busy"/"Moving" failure.
- All 3: step 19, row of feature/b never "expanded". No `rebase` in engine.log, so no move was started: feature/a stays a ready sibling, no write of its row by a move. Shutdown screenshot shows the pointer resting on "Notes", one row below the target.
- Conflicts: none in the three failing logs (no WARN/ERROR); passing runs keep no logs, so retries cannot be counted.
- Likely cause, not yet proven: rows grow a branch line after they appear, so the drag's end point lands on the next row. The step only waits for the row to exist.
