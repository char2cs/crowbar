FINISHED f9a6f48857663f5cfdbaeecbc0abb6777a38b72f
updated 2026-12-24T18:21 UTC

## Faults
| # | Sev | What a user sees | Cause | State |
|---|-----|------------------|-------|-------|
| 1 | S1 | Saving a file that is a symlink on a full disk can leave the target truncated | engine content_write wrote through the link with O_TRUNC | fixed 18e1c971f |
| 2 | S1 | Opening a non-UTF-8 or binary file and saving rewrites every byte above 0x7F | app/desktop/crates/store/src/model/editing/decode.rs reads bytes as Latin-1, documents.rs writes UTF-8 (develop web did the same) | open, belongs to crates/store; needs a decision |
| 3 | S1 | In a CRLF file, Enter adds a bare LF, so saved files have mixed line endings | editorview held raw text; the input inserts LF | fixed 61dc9065a |
| 4 | S1 | With autosave on, a file changed on disk under unsaved edits is overwritten after the next pause | app/desktop/app .../editor_panes/save/write/saving.rs autosave ignores the disk conflict | open, belongs to app/desktop/app (develop did the same) |
| 5 | S1 | Renaming or moving a file or folder leaves open editors on the old path; saving recreates the old file | nothing retargets panes or drafts (crates/store file_changes.rs, app shell state) | open, belongs to store and app |
| 6 | S2 | A link pointing outside the workspace cannot be deleted or renamed | engine safepath followed the last link | fixed a04b7798d |
| 7 | S2 | A linked folder shows as a file and cannot be expanded | engine tree used DirEntry.IsDir (develop does the same) | open: a first fix was reverted (fadc40b17) because it broke Open All Files on link cycles (store walk) and edits through the link did not follow disk changes |
| 8 | S2 | A clean editor showing "File not found" stays so when the file comes back | app .../save/write/disk.rs retries only on a full sync | open, belongs to app/desktop/app |
| 9 | S2 | In a browser tab, target=_blank links and window.open do nothing | develop does the same; needs a decision (same tab or new tab) | open |
| 10 | S2 | A browser tab's address does not follow history.pushState | the webview reports only page loads; the web view library exposes no address change event | open |
| 11 | S3 | Saving in a locked workspace shows the raw refusal, not develop's read-only message | app .../editing/document/documents.rs save_refused | open, belongs to app/desktop/app |
| 12 | S2 | Duplicating or copying a file or folder drops the executable bit and group/other read | engine mutate copy created files 0600 | fixed 350875cff |
| 13 | S2 | In a file with a byte order mark, typing at the start puts the text before the mark | editorview showed the mark as a character | fixed 786222b55 |
| 16 | S2 | Reverse video in a light terminal is black on black (pasted text in bash, search hits, selections in vim) | terminal cell_colors forced black ink; develop looks the same, dark theme unchanged | fixed b485f5e61 (deliberate difference from develop) |
| 17 | S2 | Found in review of fix 3: after pasting Windows line breaks a saved file stayed marked unsaved | mark_saved compared forms | fixed f66a4a3d3 |
| 14 | S3 | Files and folders created from the app are private (0600/0700) | engine mutate and content_write (develop does the same, deliberate) | open |
| 15 | S3 | A renamed file's open tab keeps the old name | same cause as 5 | open |
| 18 | S1 | Text typed in the last second before the app is killed or crashes is not in the draft (read, not reproduced) | drafts are written one second after typing stops (editorview quiet.rs, app keep_draft); quitting does not flush | open, needs app/desktop/app |
| 19 | S3 | Two false "unsaved" marks after pasting CRLF text (bytes on disk are right, a save clears it) | is_dirty compares raw buffers | open (review) |

Numbers 9, 10 and 18 and the items below need a decision or a change outside this unit's folders.

## Not confirmed (read only)
- Two quick saves (Ctrl+S racing autosave) are not ordered in crates/store documents.rs.
- After an engine restart a terminal tab closes and its scrollback is gone; develop does the same.

## Checked in the app (Linux, Xvfb, xfwm4)
Tree: listing, expand, a linked folder (during the reverted fix), case-only rename, new file with quotes, live update from outside, folder without permission. Editor: CRLF Enter and save, byte order mark, outside change of a clean file, find, undo and redo after save, large file, long line, image, over-size file, read-only file, markdown view, unsaved mark, close prompt, draft restored after a kill. Terminal: colours, wide characters, reverse video, less, vim, word select, copy and paste, exit. Browser: address, links, same-tab link, pages that fail to load, download, restore after restart.

## Not checked
Replace, go to line, multiple cursors, word wrap, themes beyond light, drawing files, locked branch, terminal split, mouse reporting, fast output, terminal search and links, browser back/forward/find/zoom and agent-driven pages, switching thread and Space, drag to move.

## Checks on f9a6f4885
- Rust: fmt ok; clippy (workspace, all targets, all features) ok; tests 5103 passed, 0 failed; GUI (--ignored, Xvfb + openbox) 101 passed, 0 failed; machete ok; rust rules ok; cycles ok (editorview, terminal).
- Go: build and vet ok with noEmbed, noEmbed+testhooks, noEmbed+roundtrip; test -race on the changed packages and dependents ok; golangci-lint 0 issues; deadcode clean (run with the local Go 1.27.5, the deadcode tool did not load packages under 1.26.10).
- Flows: flows-pr passed with 2 shards (a first run with 4 shards beside the Rust build failed on engine start timeouts). flows-app: 92 of 96 passed; VER-01 and VER-02 passed on rerun once secret-tool was installed; CMP-03 (shell and pane) fails at step 12 and fails the same way with the base engine (base failure, pane surface uses no changed code).
- rabbyte go, comments, folders: 0 findings in the changed folders.
- Panes (TypeScript): no file changed, checks not run.

## Review
One separate reviewer on the whole diff: (1) a file stayed unsaved after pasting CRLF text: fixed f66a4a3d3; (2) Open All Files failed on linked-folder cycles and (3) edits through a linked folder missed disk changes: the listing change was reverted fadc40b17. Re-review: no blocking fault; two cosmetic cases, row 19.
