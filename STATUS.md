QUESTION Fault 10b and UI Font Size need a decision (see table): may the store tell the sidebar which threads this window made (replaces the arrivals guess), and may every fixed px text size in the shell be moved to the scaled text size? Work goes on.
2026-12-24T18:46Z

| fault | cause | fix commit | failing test | state | look at on a Mac |
|---|---|---|---|---|---|
| 1 | Uninstall RecordAction had no confirm | 7051ed07a | header.rs uninstall_asks_first_and_says_what_goes | committed | the confirmation dialog |
| 2 | hold_then/hold_for_modal searched the active Space only | 00f6b685a | held.rs an_item_of_a_row_in_another_space_is_held_and_run | committed | Discard in Space library |
| 3 | main returned an error before any window | c045f7b9d | home_refusal.rs, halt_reason.rs | committed | the window for a read-only home |
| 4 | same as develop: its desktop shell also ends a closed chat tab's page (pane_host retire_removed); queued texts stay as stashed prompts | none | - | left as is | - |
| 5 | binding listed, no ShellCommand | e70702166 | picking.rs the_pick_shortcut_picks_in_the_focused_browser_tab | committed | Cmd+Shift+E in a browser tab |
| 6 | a failed root listing was stored as an empty one | 101c49cf9 | panel_loader.rs, files_panel.rs | committed | Files of a deleted folder |
| 7 | row menu never listed the hover verbs | 001ed77cb | row_menu.rs CASES | committed | chat and folder row menus |
| 8 | the whole subtree was reported held for a folder | f1cedae0c | dispatch.rs holding_a_row_names_the_rows_that_go_with_it | committed | delete a folder with open threads |
| 9 | marks that did not fit were wrapped out of sight (develop's shell does the same) | 6d33a4266 | space_marks.rs spaces_that_do_not_fit_are_reached_by_scrolling_the_marks | committed | many Spaces |
| 10 | scroll offset ignored what sits above the list | 570f348fc | tree_rows.rs ..._with_a_line_above_the_list_ends_in_view | first half committed; scroll on first selection of a thread made elsewhere stays open (needs the store to say which rows this window made) | - |
| 11 | dead switch; welcome had no key handling | 5fb6473af ed718d264 | welcome.rs the_keyboard_walks_the_first_run | switch and keyboard committed; menus to reproduce; UI Font Size open (about 130 fixed px text sizes) | - |
| 12 | nothing stopped a second shell on one home | 0f8bbee96 | instance_lock.rs | committed | open the app twice |
