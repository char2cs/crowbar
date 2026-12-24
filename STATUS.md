WORKING desktop notice for (c), then final checks
2026-12-24 20:21 UTC

| fault | cause | fix commit | failing test | state |
|---|---|---|---|---|
| a | a top-level move records no target and the pane required one | 3db0e25de | move-marker.test.tsx | done |
| b | engine had no rule; only the desktop checked | 76a76980c | move_thread_test.go | done |
| c | a failed keyring purge blocked the removal; the removal now answers {id, notice} | 143cb7d45, c12e95905, f438f9891 | vault_test.go, install_test.go, approval_book_test.go, uninstall_test.go | engine and CLI done; desktop does not show the notice yet |
| d | sibling deletions handled concurrently; a removed folder never re-checked the thread; a good retry left the setup item failed | 92cc8ce78, 866417988 | thread_test.go, reprovision_test.go, retry_driver_test.go | done; Detach, row Retry, chat Retry and sub-thread delete proved against the real git extension (before 866417988) |
| e | start failure detail and the not-connected notice printed the error chain | e2a57c9fb | detail_test.go, transporting_test.go | done |
| k | Expire had no production caller; the operation expiry timer now runs it | f837718c3 | repository_test.go | done |
| f | EN f4f73c9d7 already refuses the next prompt in words; origin/develop has no other word for a live agent | | | QUESTION below |
| g | the desktop pane bridge (protocol MAX_FRAME_BYTES, 256 KiB) dropped a larger answer in panehost | dae82bc7a | page_calls.rs | done: refused in plain words |
| h | origin/develop lists a link as a file too (engine/fs/internal/tree: IsDir only); the reverted HI fix broke Open All Files | none | | no change: already as develop; say if a linked folder should open anyway |
| i | blobs have three users and no owner; develop collects a thread's blobs on delete | not built | | QUESTION below |
| j | thread data was copied without sync and originals removed before the home was flushed | de4e154c0 | item_test.go | done (found by reading; not reproduced with a real power cut) |

## (c) notes
- Owner of "could never save a secret": the approval book of the extension (it now remembers whether any accepted version asked for `secret`; older installs and missing books count as "may have saved").
- QUESTION (f): origin/develop shows nothing when a folder is removed under a live agent; the next prompt is already refused with "This thread’s folder no longer exists: <dir>". Should the engine also write one warning row into the open chat when the folder disappears? Smallest way: the follower that already reacts to fs.changed appends that sentence to the threads running there.
- QUESTION (i): may the blob store be the one owner of "who uses a blob"? Ledger payloads, extension storage and folder icons each register a `Holds(ref)` lookup when built; `Collect(ref)` asks all three under the existing lock and removes the file only if none holds it; thread delete runs BlobRefs, Forget, Collect (origin/develop collects on delete). No reference counts, no second copy. Also seen: today each collector checks only its own table, so deleting one user's blob can remove identical bytes another still names. Already orphaned blobs need a one-time sweep, a separate decision.

## Disk left by a created and deleted thread
Measured (20 threads, one prompt, no tool calls; column bytes, without SQLite overhead): for good about 2.1 KB per thread: folder.db `events` (2.05 KB), agents.db `thread_tombstones` (36 B); tool-output blobs come on top (fault i). Temporary: bus.db `log_facts` 3.9 KB (retention), client.db `idempotency_records` 1.06 KB (24 h, removed now by k), operation.db `operations` 0.38 KB (capped). origin/develop (by reading only, not measured) collects tool blobs and also keeps an event-sourced tree per project.
- `/tmp/rabbyte layers api` also reports prompt/prompt.go importing lifecycle/render/site (from f4f73c9d7, already in the base); left as it is.
