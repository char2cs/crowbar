WORKING 2h run on ext-join c9ed74281d: started 19:50 UTC, expected end 21:50 UTC
2026-12-24 19:52 UTC
## Final answer of the 60 min run (on b13e62ea66); page-cache proof and disk questions of the 19:15 lead note still being worked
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
Likely cause of the slow rise and of the 4 h flattening in the 8 h run: SQLite page caches (driver default ~2 MB per connection) filling. NOT proven.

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
