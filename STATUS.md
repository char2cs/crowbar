WORKING fixes green in tests; clippy, review, real-app checks next, then commits
2026-12-24T19:02Z

| fault | cause | fix commit | failing test | state | look at on a Mac |
|---|---|---|---|---|---|
| 1 non-UTF-8 rewrite | store decode.rs maps bytes to Latin-1 chars, save writes UTF-8 | | store editing/documents.rs | fixed, not yet committed | |
| 2 autosave over newer disk | autosave writes without looking at the disk | | save/write/saving.rs | fixed, not yet committed | |
| 3 rename leaves old path | pane paths live in the shell layout (app/src/shell, unit SH) | | | to report for SH | |
| 4 File not found stays | only a full sync retried unavailable panes | | save/write/disk.rs | fixed, not yet committed | |
| 5 raw refusal in locked workspace | save sends the write although the chat is locked | | save/write/saving.rs | fixed, not yet committed | |
| 6 theme picker cut off | to reproduce | | | open | |
| 7 image paste on Linux | builder lacks with_clipboard | | webview gtk_state.rs | web view flag set; real paste not yet checked | |
| 8 keyboard stays in old web view | a hidden page keeps X focus (to confirm) | | webview gtk_state.rs | fixed at web view; not yet checked in app | |
| 9 lead: draft lost on quit | drafts written only after 1 s quiet; quit and window close did not flush | | closing.rs (two tests) | fixed, not yet committed | quit with Cmd+Q within 1 s of typing |
