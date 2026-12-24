WORKING last race tests on 79e8a0be7
2026-12-24 21:33 UTC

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
