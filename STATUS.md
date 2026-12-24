FINISHED 79e8a0be7
2026-12-24 21:37 UTC

| fault | cause | fix commit | failing test | state |
|---|---|---|---|---|
| a | a top-level move records no target and the pane required one | 3db0e25de | move-marker.test.tsx | done |
| b | engine had no rule; only the desktop checked | 76a76980c | move_thread_test.go | done |
| c | a failed keyring purge blocked the removal; the removal now answers {id, notice} | 143cb7d45, c12e95905, f438f9891 | vault_test.go, install_test.go, approval_book_test.go, uninstall_test.go | done: engine, CLI, desktop (information toast, 3c7c4f35a); the panes and phone app have no uninstall |
| d | sibling deletions handled concurrently; a removed folder never re-checked the thread; a good retry left the setup item failed | 92cc8ce78, 866417988 | thread_test.go, reprovision_test.go, retry_driver_test.go | done; Detach, row Retry, chat Retry and sub-thread delete proved against the real git extension (before 866417988) |
| e | start failure detail and the not-connected notice printed the error chain | e2a57c9fb | detail_test.go, transporting_test.go | done |
| k | Expire had no production caller; the operation expiry timer now runs it | f837718c3 | repository_test.go | done |
| f | the next prompt is already refused in words (f4f73c9d7), as develop | none | | done: no change (lead answer) |
| g | the desktop pane bridge (protocol MAX_FRAME_BYTES, 256 KiB) dropped a larger answer in panehost | dae82bc7a | page_calls.rs | done: refused in plain words |
| h | origin/develop lists a link as a file too (engine/fs/internal/tree: IsDir only); the reverted HI fix broke Open All Files | none | | done: no change (lead answer) |
| i | three users of one blob store, each checked only itself; thread delete collected nothing | 25b9f5dd1 | adapter_test.go, store_test.go | done as the lead answered; review: one ledger scan per delete, a failed check keeps the blob (e58345c1d), batched and unreadable rows kept (79e8a0be7) |
| j | thread data was copied without sync and originals removed before the home was flushed | de4e154c0 | item_test.go | done (found by reading; not reproduced with a real power cut) |

## (c) notes
- Owner of "could never save a secret": the approval book of the extension (it now remembers whether any accepted version asked for `secret`; older installs and missing books count as "may have saved").

## Disk left by a created and deleted thread
Measured (20 threads, one prompt, no tool calls; column bytes, without SQLite overhead): for good about 2.1 KB per thread: folder.db `events` (2.05 KB), agents.db `thread_tombstones` (36 B); tool-output blobs no longer stay (i). Temporary: bus.db `log_facts` 3.9 KB (retention), client.db `idempotency_records` 1.06 KB (24 h, removed now by k), operation.db `operations` 0.38 KB (capped). origin/develop (by reading only, not measured) collects tool blobs and also keeps an event-sourced tree per project.

## Review (fresh agent)
Fixed in e58345c1d: a thread delete scanned the ledger once per blob; a failed table check counted as "nobody holds it". Left: a removal that runs from the queue at start only logs the notice (as the lead asked); removing a failed folder can start the thread's retry, which may draw it again if the extension does not count its earlier answer (not traced).

## Checks
| check | commit | result |
|---|---|---|
| build and vet: noEmbed, +testhooks, +roundtrip | 79e8a0be7 | pass |
| golangci-lint 2.14.0 (changed packages), deadcode, flows lint, wire-check | 79e8a0be7 | pass |
| go test -race ./... (full) | d99ee62f2 | 2 packages failed: extkit/race (Rust target missing on the machine; passes after adding it), flows/killwrite boot tests (see below) |
| go test -race, packages changed after that and extkit/race | 79e8a0be7 | pass (267). The full suite was not rerun on 79e8a0be7 |
| flows-pr | 79e8a0be7 | 3 of 4 shards pass; shard 4 failed only UF-THR-20 (thread still "working" at the check), which passes 6/6 run alone: intermittent under load, not fixed |
| rabbyte comments, folders, layers, tree api | 79e8a0be7 | only command/timer 7 files (accepted by the lead) and two tree lines for other units' folders |
| panes tsc, eslint, prettier, knip, move-marker tests | 88999b65c | pass (that pane file unchanged since) |
| desktop: panehost tests, clippy, fmt; store tests and clippy | dae82bc7a, 3c7c4f35a | pass; crowbar crate tests not run |

## Not mine, seen
- flows/killwrite `TestRunBootMigration_*`: the migration corpus now needs 41 threads and the test asks for 40 (by the history, from bebf9018f, another unit). Not changed.
- git extension: a failing checkout hook shows git's progress line as the reason.

## Proof (d)
Detach, row Retry, chat Retry and sub-thread delete ran against the real git extension on a live daemon; this found the "retried thread still shown failed" bug (fixed, 866417988, unit test only; not replayed live). The desktop buttons were not clicked. A failed folder that still exists on disk stays after its thread is deleted (existing rule).
