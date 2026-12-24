QUESTION (a) fault 4: may P2 remove #[serde(skip)] from PaneGroup.chat_share in app/crates/layout/src/ide/pane_group.rs (one line + test), although crates/layout is another unit's? (b) fault 2: see 'Fault 2 design' below; which owner? Other faults continue.
2026-12-24 20:29 UTC

| fault | cause | fix commit | failing test | seen in the app | state |
|---|---|---|---|---|---|
| 1 new-thread text lost | investigating | - | - | - | working |
| 2 queued messages stop on tab close | the queue is JS memory of the chat page (chat-outbox); closing the tab destroys that page | - | - | - | QUESTION (design below) |
| 3 browser new window / address bar | - | - | - | - | todo |
| 4 divider position lost | chat_share is #[serde(skip)] in crates/layout (another unit's files) | - | - | - | QUESTION |
| 5 Ctrl+B / Ctrl+N (Linux) | - | - | - | - | todo |
| 6 UI font size | - | - | - | - | todo |

## Fault 2 design
- A (recommended): the engine owns the per-chat prompt queue. A prompt sent while a turn runs is stored by the daemon (client request id, text, provider/model/effort), sent when the turn ends, shown through the chat feed, taken back with the existing retract call; the web outbox only shows it. Changes api/ and app/panes; survives tab close and window close.
- B: the shell keeps a closed chat page hosted and hidden until its queue drains, and reopening the chat must get that same pane back. Needs a new pane frame, panehost and shell layout changes (likely over 200 lines), and a "has a queue" flag that copies the outbox.
