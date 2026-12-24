WORKING 2h run on ext-join c9ed74281d: started 19:50 UTC, expected end 21:50 UTC
2026-12-24 21:06 UTC
## Reply to 21:20 note (at min 76)
The HeapAlloc figures I called flat or rising are not the live heap: they include whatever was allocated while the reading was taken. The live heap from the heap profile (in use, after forced GC) does not rise:
| min | 5 | 15 | 30 | 45 | 60 | 75 |
|---|---|---|---|---|---|---|
| live heap in use, bytes (profile) | 25,586,385 | 26,078,627 | 24,519,636 | 25,575,099 | 21,375,118 | 21,963,161 |
| HeapAlloc | 22,938,992 | 28,290,712 | 30,811,576 | 28,295,088 | 37,596,512 | 33,390,272 |
| HeapObjects | 87,178 | 90,943 | 119,071 | 93,203 | 88,732 | 90,880 |
| BuckHashSys | 4,045,132 | 5,557,684 | 6,581,916 | 7,203,476 | 7,617,596 | 7,884,852 |
Data at min 76: live threads 2, spaces 2, open tabs 0 rows, thread_tombstones 36,243, folder events 181,225, log_facts 100,829 (rising again after the hourly trim), SQLite libc ~6.4 MB.

## 2h run so far (forced GC)
| min | HeapAlloc | HeapInuse | anonymous KiB | RSS KiB | BuckHashSys | SQLite libc bytes | goroutines | open db files |
|---|---|---|---|---|---|---|---|---|
| 5 | 22,938,992 | 35,905,536 | 86,404 | 138,524 | 4,045,132 | 6,250,496 | 173 | 34 |
| 15 | 28,290,712 | 42,213,376 | 90,720 | 142,840 | 5,557,684 | 6,311,936 | 178 | 34 |
| 30 | 30,811,576 | 44,064,768 | 90,676 | 142,796 | 6,581,916 | 6,434,816 | 177 | 34 |
| 60 | 37,596,512 | 52,674,560 | 85,920 | 138,552 | 7,617,596 | 6,385,664 | 186 | 37 |
No steady rise of live heap or goroutines. Hourly log trim ran about min 60 (log_facts 181,705 -> 26,090 rows); watching min 90 for HeapAlloc.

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
