WORKING live hunt in the desktop app
2026-12-24T16:40:43Z
| # | Sev | What a user sees | Cause | State |
|---|-----|------------------|-------|-------|
| 1 | S2 | Queued follow-ups are not sent after their chat tab is closed (texts are kept as stashed prompts) | the chat page owns the queue; closing the tab destroys the page | open; needs app/desktop or a daemon-side queue |
| 2 | S2 | Linux desktop: Ctrl+V with an image in the clipboard does nothing, and "Paste image" says it could not read the clipboard | the web view builder does not enable script clipboard access (wry `with_clipboard`), and WebKitGTK gives the paste event no image data | belongs to app/desktop/crates/webview |
