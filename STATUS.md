SHELL HALF NOT STARTED, plan without it. SH's ask-before-recreating-a-deleted-file is RESTORED at b9f2643c7 (seen in the app). Running the full checks on c822817ef.
2026-12-24 21:15 UTC

| fault | cause | fix commit | failing test | seen in the app | state |
|---|---|---|---|---|---|
| 1 theme picker cut off | the popover card was held to the window's height but its content neither shrank nor scrolled | 89dcd0ce7 | theme_popover/hosting.rs a_short_window_scrolls_to_every_part_of_the_editor | 900x420: wheel reaches the controls row | done |
| 2 narrow window with sidebar | below 640 pt the sidebar is a drawer over the content; sidebar geometry and panel rules are the same as origin/develop | none | - | - | report only |
| 3 tab of a gone folder | the root listing failure was toasted besides what the panel says (SH 101c49cf9), and that message was one clipped line | 5b51a4f85 | panel_loader.rs only_a_folder_below_the_root..., message.rs a_long_message_wraps... | no toast, message readable; the file tab says File not found | done |
| 4 Move to list | not reproduced on X11 + xfwm4: with 70 folders the GTK submenu has scroll arrows, the wheel works and target 70 is reachable | none | - | screenshots | no change |
| 5 pop-out theme preview / reveal | dress_pip read only the stored theme; reveal acted on the pop-out's own sidebar | 7fe9ba6ac | pip_theme.rs a_floating_window_previews..., extension_tabs.rs revealing_a_folder_from... | preview seen mid-drag; reveal NOT seen in the app (no extension view in this build) | done |
| 6 pasted CRLF leaves a tab unsaved (LEAD 20:40) | is_dirty compared raw buffers | on claude/ext-d3 | document.rs pasted_windows_breaks_leave_a_*_file_clean | paste, save, undo, redo run in the app; the typed-while-a-save-lands case only in the test | done |
| 7 Linux image paste | WebKitGTK gives the paste event no data for a picture | 0b496ca3f c4f1008c0 afcac65a1 | clipboard-picture.test.ts | Ctrl+V attaches the picture. Outside the Linux desktop view the clipboard is never read, so one paste cannot insert twice (unit tests, not run in a macOS or browser view) | done |
| 8 conditional write | read and write were two calls | | | | NOT BUILT: daemon half is unit VW's, shell half not started |
| 9 draft of a removed folder (lead) | the composer's params kept the folder id after the folder left the space's tree; origin/develop's shell does not handle it, so: moved to the space and says so (the removed record's parent is not known) | d440aec2f | new_thread.rs a_draft_in_a_removed_folder_moves... | removed a folder with a typed draft: notice shown | done |
| save of a deleted file asks first (freeze) | SH's ask was withdrawn in favour of the conditional write | b9f2643c7 (revert of 4c5a326e6) | SH's tests, restored | Ctrl+S asks before creating it again | done |


## Notes
- fmt was broken for a while by fd7ddd9ef (module with no file); fixed by a later join.
- Review finding left as is: a rejected clipboard read on Linux is silent (clipboard-picture.ts), so a real read failure is not said.
- Faults 1 to 7 and 9 were on claude/ext-d3 with clippy, fmt, the tests of the touched crates and check-standards (touched files) passing; the full check list is still to run.
- 8: I pushed a daemon half (309736fc1) before reading the 21:17 STOP, and reverted it; nothing under api/ differs from claude/ext-join because of it.

