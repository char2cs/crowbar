FINISHED e20ed50a4 (SHELL HALF of the conditional write NOT STARTED, step 0 of 6: plan without it)
2026-12-24 21:23 UTC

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


## Checks
On c822817ef (all of them):
- passed: clippy, fmt, tests (5204), GUI tests (102), machete, cycles, rabbyte comments, eslint, knip, tsc, prettier, react-doctor
- web coverage: 1 of 10585 fails, routes/_shell/index.test.ts "sends an install with no host to the add-host screen". Same failure on claude/ext-join at 565d0d358; passes on c9ed74281d. Looks like the P1 empty-browser change. Not touched.
- check-rust-rules: 11 findings, 2 of them mine, fixed in d36e9d70c; 9 left in layout, platform, webview (joined work)
- rabbyte folders: 2 findings, both fixed (d36e9d70c and the last commit)
After those fixes only: fmt, clippy, the crowbar tests (1014), composer web tests (1234), eslint, tsc, knip and the touched folders were run again. The full list was NOT repeated on the finished commit.

## Notes
- Review by a fresh agent: 1 real defect (draft thrown out of a folder still being made), fixed in bddc88b44. Left: a rejected clipboard read on Linux is silent.
- Conditional write: the daemon half is unit VW's. I pushed one (309736fc1) before reading the STOP and reverted it (11a6e38ce and before). The shell half is not started.
- A save of a deleted file asks first again (b9f2643c7).
- Not done from LEAD.md: is_dirty in a large CRLF file with unsaved text copies it twice per call; not measured.
- The joined claude/ext-join has 13 functions in data_events.rs (rule check); fixed on claude/ext-d3.
