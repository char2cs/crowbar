WORKING final checks on 6084eb1d2 and review
2026-12-24 20:39 UTC

| fault | cause | fix commit | failing test | seen in the app | state |
|---|---|---|---|---|---|
| 1 theme picker cut off | the popover card was held to the window's height but its content neither shrank nor scrolled | 89dcd0ce7 | theme_popover/hosting.rs a_short_window_scrolls_to_every_part_of_the_editor | 900x420: wheel reaches the controls row | done |
| 2 narrow window with sidebar | below 640 pt the sidebar is a drawer over the content; sidebar geometry and panel rules are the same as origin/develop | none | - | - | report only |
| 3 tab of a gone folder | the root listing failure was toasted besides what the panel says (SH 101c49cf9), and that message was one clipped line | 5b51a4f85 | panel_loader.rs only_a_folder_below_the_root..., message.rs a_long_message_wraps... | no toast, message readable; the file tab says File not found | done |
| 4 Move to list | not reproduced on X11 + xfwm4: with 70 folders the GTK submenu has scroll arrows, the wheel works and target 70 is reachable | none | - | screenshots | no change |
| 5 pop-out theme preview / reveal | dress_pip read only the stored theme; reveal acted on the pop-out's own sidebar | 7fe9ba6ac | pip_theme.rs a_floating_window_previews..., extension_tabs.rs revealing_a_folder_from... | preview seen mid-drag; reveal NOT seen in the app (no extension view in this build) | done |
| 6 CRLF shown as changed | NOT REPRODUCED, closed per LEAD.md. Tried uniform, mixed, BOM, no final newline, .md, .ts, .csv, cursor movement, restart with tabs open, change on disk while open: no tab turned dirty, opening left git status clean. The extension diff views were not available (git extension not bundled in this build) | none | - | screenshots | closed |
| 7 Linux image paste | WebKitGTK gives the paste event no data for a picture | 0b496ca3f c4f1008c0 afcac65a1 | clipboard-picture.test.ts | Ctrl+V attaches the picture. Outside the Linux desktop view the clipboard is never read, so one paste cannot insert twice (unit tests, not run in a macOS or browser view) | done |
| 8 autosave overwrites a disk change | read and write are two calls; the write is unconditional | none | - | - | NOT BUILT (see notes) |
| 9 draft of a removed folder (lead) | the composer's params kept the folder id after the folder left the space's tree; origin/develop's shell does not handle it, so: moved to the space and says so (the removed record's parent is not known) | d440aec2f | new_thread.rs a_draft_in_a_removed_folder_moves... | removed a folder with a typed draft: notice shown | done |

## 8: conditional document write, not built
Answered by LEAD.md (yes, not for tonight's build). Nothing was changed for it.
- The daemon has no conditional write and no version word for documents (searched If-Match, baseVersion, revision, 409 in api/internal). So the names would be `version`, `baseVersion`, 409 `document_changed`.
- Daemon side: `engine/workbench/file/internal/content` reads and writes; `app/access/document/service.go` resolves; a per-path lock would be a field of the file `Engine`.
- Shell side is the larger half: the read result, `DocumentRequest::{Read, DiskRead, Reloaded, Saved, SavedAs}`, `editorview::Document`, restored drafts and save-as all need the version; these are the files unit SH is changing.
