WORKING checks and review, then 8 as LEAD.md answers it
2026-12-24 20:26 UTC

| fault | cause | fix commit | failing test | seen in the app | state |
|---|---|---|---|---|---|
| 1 theme picker cut off | the popover card was held to the window's height but its content neither shrank nor scrolled | 89dcd0ce7 | theme_popover/hosting.rs a_short_window_scrolls_to_every_part_of_the_editor | 900x420: wheel reaches the controls row | done |
| 2 narrow window with sidebar | below 640 pt the sidebar is a drawer over the content; sidebar geometry and panel rules are the same as origin/develop | none | - | - | report only |
| 3 tab of a gone folder | the root listing failure was toasted besides what the panel says (SH 101c49cf9), and that message was one clipped line | 5b51a4f85 | panel_loader.rs only_a_folder_below_the_root..., message.rs a_long_message_wraps... | no toast, message readable; the file tab says File not found | done |
| 4 Move to list | not reproduced on X11 + xfwm4: with 70 folders the GTK submenu has scroll arrows, the wheel works and target 70 is reachable | none | - | screenshots | no change |
| 5 pop-out theme preview / reveal | dress_pip read only the stored theme; reveal acted on the pop-out's own sidebar | 7fe9ba6ac | pip_theme.rs a_floating_window_previews..., extension_tabs.rs revealing_a_folder_from... | preview seen mid-drag; reveal NOT seen in the app (no extension view in this build) | done |
| 6 CRLF shown as changed | tried uniform, mixed, BOM, no final newline, .md, .ts, .csv: no tab turned dirty, git status clean; looking further | | | not reproduced so far | open |
| 7 Linux image paste | WebKitGTK gives the paste event no data for a picture | 0b496ca3f c4f1008c0 afcac65a1 | clipboard-picture.test.ts | Ctrl+V attaches the picture. Outside the Linux desktop view the clipboard is never read, so one paste cannot insert twice (unit tests, not run in a macOS or browser view) | done |
| 8 autosave overwrites a disk change | read and write are two calls; the write is unconditional | none (design only) | - | - | QUESTION |
| 9 draft of a removed folder (lead) | the composer's params kept the folder id after the folder left the space's tree; origin/develop's shell does not handle it, so: moved to the space and says so (the removed record's parent is not known) | d440aec2f | new_thread.rs a_draft_in_a_removed_folder_moves... | removed a folder with a typed draft: notice shown | done |

## Question 8: conditional document write (not built)
- Read reply gains `version`: SHA-256 of the bytes on disk. Write reply returns the new one.
- `PUT /v1/documents/content` gains optional `baseVersion`. If present and the file's current version differs (or the file is gone), the engine writes nothing and answers 409 `document_changed`. Absent means unconditional, so an explicit overwrite and Save As are unchanged.
- The engine compares and replaces under one per-path lock. This closes the gap between Crowbar's own writers; an outside program writing between the engine's compare and rename can still lose, but the window shrinks from two round trips to one system call pair.
- Shell: `Document` already owns what disk held (saved text); the version is kept beside it, set by the same read or write reply. Autosave sends it; 409 takes the existing "changed on disk" path. No retry, no timer.
- Web pane editor, if it writes documents, sends the same field.
