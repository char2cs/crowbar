QUESTION Fault 4: may the shell keep a closed chat tab's web view alive while it has queued prompts (needs a page-to-shell signal in app/panes, outside this unit), or should the outbox move out of the page? Work on the other faults continues.
2026-12-24T18:30Z

| fault | cause | fix commit | failing test | state | look at on a Mac |
|---|---|---|---|---|---|
| 1 | Uninstall RecordAction had no confirm | - | header.rs uninstall_asks_first_and_says_what_goes | written, build running | the confirmation dialog |
| 2 | hold_then/hold_for_modal searched the active Space only | - | held.rs an_item_of_a_row_in_another_space_is_held_and_run | written | Discard in Space library |
| 3 | main returned an error before any window | - | home_refusal.rs, halt_reason.rs | written | the window for a read-only home |
| 4 | outbox lives in the chat tab's web view; develop's is global and keeps sending after close | - | - | question, not fixed | - |
| 5 | binding listed, no ShellCommand | - | picking.rs the_pick_shortcut_picks_in_the_focused_browser_tab | written | Cmd+Shift+E in a browser tab |
| 6 | a failed root listing was stored as an empty one | - | panel_loader.rs, files_panel.rs | written | Files of a deleted folder |
| 7 | row menu never listed the hover verbs | - | row_menu.rs CASES | written | chat and folder row menus |
| 8 | the whole subtree was reported held for a folder | - | dispatch.rs holding_a_row_names_the_rows_that_go_with_it | written | delete a folder with open threads |
| 9 | marks that did not fit were wrapped out of sight (develop's shell does the same) | - | space_marks.rs spaces_that_do_not_fit_are_reached_by_scrolling_the_marks | written | many Spaces |
| 10 | scroll offset ignored what sits above the list | - | tree_rows.rs ..._with_a_line_above_the_list_ends_in_view | first half written; scroll on first selection of a thread made elsewhere stays open (needs the store to say which rows this window made) | - |
| 11 | dead switch; welcome had no key handling | - | welcome.rs the_keyboard_walks_the_first_run | switch and keyboard written; menus to reproduce; UI Font Size open (about 130 fixed px text sizes) | - |
| 12 | nothing stopped a second shell on one home | - | instance_lock.rs | written | open the app twice |
