FINISHED ac743bde3379b6c5483fdfac2ba65de740941516
2026-12-25 08:08 UTC
Waited for a replacement commit until 08:00 UTC: none announced on claude/ext-lk-lead, so no checks ran after ac743bde33. This session ends now.
## ac743bde3379b6c5483fdfac2ba65de740941516
- flows-pr: PASS (01:18:41-01:27:52) and PASS (01:27:52-01:35:08), nothing beside them.
- migration corpus -race: PASS (01:35:08-01:39:10).
- 2h endurance (01:39:10-03:40:23): 0 failed operations, 0 errors, 0 restarts, 0 dead letters, 0 expired leases. The harness reports TWO missed bars, so the test is red:
  - RSS median grew 2,648 KiB in hour 2, allowed 1,024 (written down, not investigated).
  - goroutines 158..172 around median 168, allowed +/-5%: the only samples under 160 are the two taken at 7,201 s, after the load had stopped.
  - thread 54,047; terminal 54,048; tree 54,048; git 54,047; reconnect 54,047. Engine log: 108,128 INFO, 1 WARN (codex catalogue refresh at boot), 0 ERROR.
  - RSS medians per 10 min, KiB: 117290 118664 119642 120290 122244 121838 122794 123278 123412 123610 123966 126012; final two samples 140516. Hour 2 first quarter 123,112, last quarter 125,760.

## bf090de7ce12d910efe88312f88ed7761e82598b
- migration corpus -race: PASS (00:57:50-01:02:35).
- flows-pr, repeated: PASS (01:03:57-01:10:52) and PASS (01:10:52-01:18:23).
- flows-pr first two attempts (00:52, 00:56): every shard failed at TestFlows sample build "workflow": rust target wasm32-wasip2 not installed for my test user. My setup, not the product; installed, both runs repeated.
## Stopped memory follow-up (00:27/00:39 notes), data only
runtime.MemProfile is linked into a release-tag build: internal/api/route/system/pprof imports net/http/pprof -> runtime/pprof; mounted in internal/api/container.go. The desktop diagnostics export reads /debug/pprof/heap?debug=1.
A/B on 2c5b36fee9 (profiler on / MemProfileRate=0), stopped at 20 of 40 min, one reading each (noisy, no medians):
| min | on: anonymous KiB | off: anonymous KiB | on: BuckHashSys | off: BuckHashSys |
| 0 | 105,756 | 86,888 | 2,829,819 | 1,449,091 |
| 5 | 93,804 | 90,824 | 4,127,939 | 1,449,091 |
| 10 | 96,372 | 87,572 | | 1,449,091 |
| 15 | 107,264 | 91,536 | 5,695,443 | 1,449,091 |
| 20 | 91,720 | 80,144 | 6,172,675 | 1,449,091 |
libc 6.0-6.5 MB in both. Folder stream: snapshot version equalled the newest event version when read once.

## Clean run on d6b9d9982a (22:25-00:25 UTC, 100ms, no pprof, no forced GC, no extra sampler)
Gate MISSED on RSS only: median grew 2,764 KiB over the measured hour, allowed 1,024. Everything else passed.
thread, terminal, tree, git 54,187 each; reconnect 54,186; 0 failed. Dead letters 0, expired leases 0, restarts 0, goroutines within band.
Engine log kept: 108,404 INFO, 1 WARN (codex catalogue refresh at boot), 0 ERROR.
Harness RSS medians per 10 min, KiB (0-9 ... 110-119): 117868 119420 120760 121360 122088 122846 124200 125094 125998 126580 125138 126672. Two final samples after the load stopped: 144158.
First quarter of hour 2: median 124,108; last quarter: 126,872.
So the earlier miss (2,164 KiB) was not caused by my sampling.
What it is: live heap was flat net of open terminals and SQLite was flat in the measured run on c9ed74281d; the profiler table grew 0.72 MB in that run's second hour. That explains only part of 2.7 MiB; the rest is not attributed (most likely Go heap pages staying resident, NOT proven). Not measured in this run.

## The failed reconnect (21:53 note)
Not the engine, as far as the code shows: a harness race at the end of the load window, widened by a busy machine.
- Go's net dialer returns "i/o timeout" without ever calling connect when the context deadline has already passed (src/net/dial.go, partialDeadline in dialSerial). The only deadline on that dial is the load window's.
- load.go records a cycle error whenever ctx.Err() == nil; ctx.Err() can still be nil for a moment after the deadline, until the context's timer fires.
- A full accept backlog on a unix socket gives "resource temporarily unavailable" at once, not a timeout (backlog is somaxconn, 4096).
- The .hooks socket is a testhooks-only fault proxy (cmd/crowbar/serve/internal/hook/internal/proxy) in front of the engine socket.
Not proven: the report does not give the time of the failure. A second one with a kept log would show it. No code changed.

## Earlier results
Verdict: no memory leak. Live heap, net of open terminals, is flat for 2 h and 273,030 operations. The endurance gate missed on RSS (2,164 KiB grown in hour 2, 1,024 allowed) and on one goroutine sample; figures below. No code changed.

## 2 h run on ext-join c9ed74281d (100ms, 19:50-21:50 UTC)
thread 54,605; terminal 54,606; tree 54,606; git 54,607; reconnect 54,606 with 1 failure. About 2,270/min.
| min | live heap B (profile) | terminal parser B | heap net of parsers | BuckHashSys | anonymous KiB | SQLite libc B | open db files | goroutines |
|---|---|---|---|---|---|---|---|---|
| 5 | 25,586,385 | 4,195,711 | 21,390,674 | 4,045,132 | 86,404 | 6,250,496 | 34 | 173 |
| 30 | 24,519,636 | 4,195,711 | 20,323,925 | 6,581,916 | 90,676 | 6,434,816 | 34 | 177 |
| 60 | 21,375,118 | 0 | 21,375,118 | 7,617,596 | 85,920 | 6,385,664 | 37 | 186 |
| 75 | 21,963,161 | 0 | 21,963,161 | 7,884,852 | 97,756 | 6,569,984 | 37 | 179 |
| 90 | 20,846,363 | 0 | 20,846,363 | 8,090,548 | 98,960 | 6,262,784 | 37 | 181 |
| 105 | 23,456,399 | 4,195,711 | 19,260,688 | 8,234,212 | 94,740 | 6,385,664 | 37 | 177 |
| 115 | 28,718,335 | 8,391,422 | 20,326,913 | 8,315,340 | 110,804 | 6,324,224 | 37 | 205 |
| 119 | 26,114,148 | 4,195,711 | 21,918,437 | 8,342,204 | 90,852 | 6,262,784 | 37 | 206 |
Each open terminal holds a 4 MiB parser buffer (charmbracelet/x/ansi Parser.SetDataSize). The earlier 28.3 -> 30.8 -> 37.6 MB readings were HeapAlloc, which also counts open terminals and unswept or in-flight allocations.
Second hour: heap net of parsers +0.54 MB (about 4 B per operation, inside +/-1.3 MB noise); BuckHashSys +0.72 MB (about 5 KB per 1,000 operations).
Data at min 60/90/115: thread_tombstones ~30k/42,270/52,825; folder events 150k/211,365/264,141; log_facts 26k (just trimmed)/173,173/299,838; live threads 2-5; spaces 2; open tabs 0.
SQLite cache ceiling: 500 pages x 4,096 = 2,048,000 B per connection; 34-37 open = 70-76 MB; pool maximum 51 = 104 MB. Actual use stays 6.3-6.6 MB, so the caches are not what grows.

## Gate result (rss_bar.go untouched)
- RSS median grew 2,164 KiB over the measured hour, allowed 1,024. My per-minute sampling (pprof reads, a few forced GCs) ran beside it and may have added to RSS, so this is not a clean gate run.
- Goroutines 153..172, median 167, allowed +/-5%: the 153 is the final sample after the load stopped; in-load samples were 164-173.
- One reconnect failed: dial crowbar.sock.hooks: i/o timeout. Cause NOT known; the engine log was removed with the test's directory.
- Dead letters 0, expired leases 0, restarts 0.
Harness RSS medians per 10 min, KiB (0-9 ... 110-119): 119368 120610 121888 122792 123456 123980 124832 126224 125888 127040 126120 127326.
My anonymous medians per 10 min, KiB: 92296 94324 94382 99058 96166 97394 99160 98396 98876 97434 100244 107308.
The last bin is up because the Go heap region was temporarily less returned at min 110-117 (90,852 KiB again at 119).

## CORRECTION to the first answer
The slow non-heap rise is NOT SQLite page caches. SQLite memory is flat. It is the Go runtime memory profiler's stack table (BuckHashSys).

## Lead 19:15 questions
1. Where the anonymous memory goes (measured from runtime MemStats and the libc allocator's page map in /proc/PID/mem):
- 2h run, min 5->30: anonymous +4.4 MB. 64 KiB-aligned regions +2.3 MB; BuckHashSys +2.5 MB; SQLite libc +0.18 MB; Go heap region +1.9 MB; stacks, MSpan, GC metadata flat.
- 60m run, min 5->58: BuckHashSys +3.42 MB against 64 KiB-aligned regions +3.45 MB.
- BuckHashSys rise slows: +1.5 MB (min 5-15), +1.0 (15-30), +0.55 (30-45), +0.33 (45-58). One entry per distinct allocation stack and size; Go never frees them. No fixed ceiling, it converges.
- SQLite: default cache_size -2000 = 2,048,000 bytes per connection (no PRAGMA sets it, no mmap_size). Pool maxima: 9 store pools x4, bus log reads 4, 2 event stores x4, 2 snapshot stores x1, ledger writer x1 = 51 connections, page cache ceiling 104 MB (idle connections above 2 per pool are closed). Measured: 34 open database files, libc holds 6.25-6.6 MB, flat over 31 min.
2. Bound: live heap stays about 23-34 MB; process memory has no proven hard ceiling because of the profiler table, though it is converging and SQLite cannot pass about 104 MB of cache.
   rss_bar.go: no; at 2h it compares the first and last quarter of hour 2 with 1 MiB allowed, which is the size of this table's growth and smaller than sample noise (RSS swings +/-10 MB), so it does not tell a leak from tables filling.
   Measure instead: live heap after a forced GC (heap in use), head against tail, and goroutines; report BuckHashSys and libc bytes beside RSS. Bar not changed, owner decides.
3. Disk:
- bus.db log_facts: trimmed hourly by bus.retentionLoop -> adapter/log/retention.go Retain (keeps <=10,000 per source and <=7 days).
- folder.db events: only DeleteStream (adapter/eventstore/tx.go), reached through ax.Forget on space removal; nothing trims a living space's stream.
- agents.db thread_tombstones: nothing deletes (engine/agent/internal/thread/store/internal/recordtable/records.go).
- origin/develop: same events table and same delete-on-Forget; no log_facts or thread_tombstones there (by name search).
- Per load round (one thread created and deleted, plus the tree cycle beside it), measured over 13,152 threads before the first hourly trim: thread_tombstones 1 row, ~93 B with index; folder events 5 rows, ~2,670 B with index; log_facts 12 rows, ~8,500 B with indexes (trimmed later).

## 60 min run on b13e62ea66
Verdict: no memory leak found. The live Go heap does not grow with operations; resident memory rises only a few MiB, outside the live heap. No code changed, claude/ext-lk not pushed.

## Run
60 min, pace 100ms, 142,221 operations, 0 failed, 2,370/min (99% of the 2,400/min target).
thread 28,443; terminal 28,444; tree 28,444; git 28,445; reconnect 28,445 (~474/min each). Soak test passed, RSS bar untouched.
In operations this is about 10 h at the normal 1 s pace.

## What grew (bytes; forced GC before each profile)
| measure | owner | min 5 | min 15 | min 30 | min 45 | min 58 | per operation |
|---|---|---|---|---|---|---|---|
| live heap, profile in use | whole engine | 31,357,156 | 30,852,401 | 30,823,496 | 32,433,456 | 26,625,053 | no growth |
| HeapAlloc after GC | Go runtime | 27,641,992 | 30,940,576 | 28,579,608 | 31,224,840 | 33,672,928 | noise, +/- 3 MB |
| heap objects | Go runtime | 85,142 | 134,395 | 93,617 | 134,966 | 104,090 | no trend |
| anonymous resident | process | 90,546,176 | 94,183,424 | 94,748,672 | 103,215,104 | 93,388,800 | see medians |
| 64 KiB-aligned regions | C-style allocator used by SQLite (attribution partly inferred) | 9,711,616 | 11,194,368 | 12,181,504 | 12,890,112 | 13,160,448 | ~28 B |
| data directory on disk (not memory) | SQLite files | 79,433,728 | 134,078,464 | 216,821,760 | 299,339,776 | 363,606,016 | ~2.3 KB |

10-minute medians, KiB:
| minutes | 0-9 | 10-19 | 20-29 | 30-39 | 40-49 | 50-59 |
|---|---|---|---|---|---|---|
| RSS | 145,582 | 147,806 | 149,880 | 150,508 | 151,664 | 153,068 |
| anonymous | 93,586 | 95,618 | 97,692 | 98,256 | 99,348 | 100,752 |
| file-backed | 51,996 | 52,188 | 52,188 | 52,316 | 52,316 | 52,380 |

Anonymous rises 7.2 MiB across the medians. About 3 MiB is the 64 KiB-aligned regions; the rest is consistent with Go runtime memory held but not live (noisy estimate).
Wasm and other executable code: flat at 18 MB. Goroutine profiles 177-199. Open files ~90, flat.
Cause of the slow rise: the Go memory profiler stack table (see correction above), not SQLite.

## Seen while reading code, not memory, not changed
- idempotency store: Expire has no production caller, so HTTP idempotency records stay on disk until the same key is reused after 24 h. The soak sends no keys, so this was not exercised.
- thread_tombstones gains one row per deleted thread and nothing removes them (disk).

## Fixes
None. No after-fix run and no diff review, as there is no diff.

## Checks
Code checks (build tags, race tests, lint, deadcode, rabbyte): not run, nothing changed.

## Deviations
- The soak was started with the same go test line soak.sh runs, not `make flows-soak`: `make generate` also builds Rust test guests and this user had no cargo.
- GOMAXPROCS=2 did not reach the engine (the harness does not pass it on); the engine ran on 4 CPUs.
- ext-jc never reported BUILD FIXED; the duplicate declaration was dropped in the working copy only and since restored.

## What a 2 h run at 100 ms can and cannot show
Can: growth per operation over ~285k operations; a leak of roughly 25 B/op or more would have shown above the heap noise already in 1 h.
Cannot: anything tied to wall-clock age (24 h expiry), paths the load never takes (idempotency keys, provider swap, LSP, long-lived chats), leaks smaller than the noise, or where the SQLite caches finally level off.
