QUESTION P2 fault 4: the divider share is dropped by #[serde(skip)] on PaneGroup.chat_share in app/crates/layout/src/ide/pane_group.rs; may P2 change that attribute (one line + a test in the same file), although crates/layout belongs to another unit? Working on the other faults meanwhile.
2026-12-24 20:28 UTC

| fault | cause | fix commit | failing test | seen in the app | state |
|---|---|---|---|---|---|
| 1 new-thread text lost | investigating | - | - | - | working |
| 2 queued messages stop on tab close | - | - | - | - | todo |
| 3 browser new window / address bar | - | - | - | - | todo |
| 4 divider position lost | chat_share is #[serde(skip)] in crates/layout (another unit's files) | - | - | - | QUESTION |
| 5 Ctrl+B / Ctrl+N (Linux) | - | - | - | - | todo |
| 6 UI font size | - | - | - | - | todo |
