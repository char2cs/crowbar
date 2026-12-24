WORKING failing tests written; base build compiling, then fixes
2026-12-24T18:52Z

| fault | cause | fix commit | failing test | state | look at on a Mac |
|---|---|---|---|---|---|
| 1 non-UTF-8 rewrite | store decode.rs maps bytes to Latin-1 chars, save writes UTF-8 | | store editing/documents.rs | in work | |
| 2 autosave over newer disk | autosave writes without looking at the disk | | save/write/saving.rs | in work | |
| 3 rename leaves old path | pane paths live in the shell layout (app/src/shell, unit SH) | | | to report for SH | |
| 4 File not found stays | only a full sync retried unavailable panes | | save/write/disk.rs | in work | |
| 5 raw refusal in locked workspace | save sends the write although the chat is locked | | save/write/saving.rs | in work | |
| 6 theme picker cut off | to reproduce | | | open | |
| 7 image paste on Linux | builder lacks with_clipboard | | webview gtk_state.rs | in work | |
| 8 keyboard stays in old web view | a hidden page keeps X focus (to confirm) | | webview gtk_state.rs | in work | |
