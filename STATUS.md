WORKING flows (Rust, Go checks passed; review fixed)
updated 2026-12-24T17:49 UTC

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
