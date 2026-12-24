WORKING final checks
2026-12-24T17:25:37Z
| # | Sev | What a user sees | Cause | State |
|---|-----|------------------|-------|-------|
| 1 | S2 | Queued follow-ups are not sent after their chat tab is closed (texts are kept as stashed prompts) | the chat page owns the queue; closing the tab destroys the page | open; needs app/desktop or a daemon-side queue |
| 2 | S2 | Linux desktop: Ctrl+V with an image in the clipboard does nothing, and "Paste image" says it could not read the clipboard | the web view builder does not enable script clipboard access (wry `with_clipboard`), and WebKitGTK gives the paste event no image data | belongs to app/desktop/crates/webview |
| 3 | S1 | A new thread's first turn ignores the chosen permission level (Guarded runs as auto), model and effort | with text only, the prompt travels in the thread-create request, which carries none of the three; the level is written after launch | belongs to app/panes/src/components/layout/draft and api/internal/app/flow/newthread |
| 4 | S3 | Every answered permission prompt logs "slow request" WARN | the long-held hook route is not exempt from the slow-request warning (same on develop) | belongs to api/internal/api/middleware |
| 5 | S3 | Chat row menu lacks "New thread" and "Remove" (hover buttons still work) | native row menu builds only rename, folder, move, kill | belongs to app/desktop/crates/sidebarview |
| 6 | S2 | Editing a queued or failed message replaces text already typed in the composer | the edit action loads over the draft (same on develop, so not changed here) | open; needs a decision |
| 7 | S3 | The chat page hit an error boundary once ("Plate hooks must be used inside a Plate"); not reproduced | unknown | open |
| 8 | S2 | Deleting a thread leaves its transcript, tool payloads, pasted images and files on disk | nothing on the delete path forgot the ledger or removed the thread directory | fixed f017501df + 4702a9b5f (tool payload blobs are still left, see 10) |
| 9 | S2 | Deleting a thread whose agent is idle and was never viewed leaves the agent process running | delete forgot records without ending runners | fixed 1136310d1 |
| 10 | S3 | A deleted thread's tool payload blobs stay on disk | the content store is shared with extension storage and folder icons; no reference check spans all owners | open; needs a cross-owner check in api/internal/adapter |
| 11 | S3 | A runner still exiting during a delete can write one "runner ended" ledger row for the deleted thread | stop does not wait for the exit handler to finish | open; needs stop to wait for the exit |
| 12 | S3 | A prompt sent to a parent while its sub-thread is still stopping for delete can start an agent on the deleted thread | delete holds nothing across stop and forget (before, no agent was ended at all) | open; needs a per-thread hold in delete |
