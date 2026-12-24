WORKING running all checks on the last commit
2026-12-24T19:27Z

| fault | cause | fix commit | failing test | state | look at on a Mac |
|---|---|---|---|---|---|
| 1 non-UTF-8 rewrite | bytes read as Latin-1, saved as UTF-8 | dbb32067c + eb050ad2f | store editing/documents.rs | fixed, pushed | open a Latin-1 file: read-only, reason chip after the path |
| 2 autosave over newer disk | autosave wrote without reading | eb050ad2f | save/write/saving.rs | fixed, pushed | autosave on, change the file outside while typing |
| 5 raw refusal in locked workspace | save sent although locked | eb050ad2f | save/write/saving.rs | fixed, pushed | Cmd+S in a locked workspace |
| 4 File not found stays | only a full sync retried | eb050ad2f | save/write/disk.rs | fixed, pushed | delete an open file, create it again |
| 8 keyboard stays in old web view | a hidden page kept X focus | 8c5ce2ecc | webview gtk_state.rs | fixed at web view level (Linux), not checked in the app | macOS WKWebView hidden path unchanged |
| 7 image paste on Linux | paste event has no image data | none (fc513f8bd reverted) | - | left out, needs app/panes | - |
| 6 theme picker cut off | not investigated | - | - | open | - |
| 3 rename, 9 draft on quit | - | - | - | handed to unit SH by lead 19:22 | - |
