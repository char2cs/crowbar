QUESTION 8: may the document write name the version it was based on, so the daemon refuses a stale autosave (design below)? Other faults go on.
2026-12-24 20:03 UTC

| fault | cause | fix commit | failing test | seen in the app | state |
|---|---|---|---|---|---|
| 1 theme picker cut off | | | | | open |
| 2 narrow window with sidebar | below 640 pt the sidebar is a drawer over the content; sidebar geometry and panel rules are the same as origin/develop | none | - | - | report only |
| 3 tab of a gone folder | | | | | open |
| 4 Move to list | | | | | open |
| 5 pop-out theme preview / reveal | | | | | open |
| 6 CRLF shown as changed | | | | | open |
| 7 Linux image paste | WebKitGTK gives the paste event no data for a picture; the page never read the clipboard | 0b496ca3f | chat-paste-plugin.test.tsx | Ctrl+V adds pasted-image.png | done |
| 8 autosave overwrites a disk change | read and write are two calls; the write is unconditional | none (design only) | - | - | QUESTION |
| 9 draft of a removed worktree (lead) | | | | | open |

## Question 8: conditional document write (not built)
- Read reply gains `version`: SHA-256 of the bytes on disk. Write reply returns the new one.
- `PUT /v1/documents/content` gains optional `baseVersion`. If present and the file's current version differs (or the file is gone), the engine writes nothing and answers 409 `document_changed`. Absent means unconditional, so an explicit overwrite and Save As are unchanged.
- The engine compares and replaces under one per-path lock. This closes the gap between Crowbar's own writers; an outside program writing between the engine's compare and rename can still lose, but the window shrinks from two round trips to one system call pair.
- Shell: `Document` already owns what disk held (saved text); the version is kept beside it, set by the same read or write reply. Autosave sends it; 409 takes the existing "changed on disk" path. No retry, no timer.
- Web pane editor, if it writes documents, sends the same field.
