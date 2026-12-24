WORKING lead items A (open tabs follow renames) and B (drafts flushed on quit and close)
2026-12-24T19:37Z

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
| 10 | scroll offset ignored what sits above the list; the sidebar guessed made-here threads from the listing | 570f348fc 74358a095 | tree_rows.rs ..._line_above_the_list..., ..._made_elsewhere_is_left_alone... | committed | a thread made here scrolls into view, one made elsewhere does not |
| 11 | dead switch; welcome had no key handling | 5fb6473af ed718d264 d328bb571 | welcome.rs | committed; UI Font Size same as develop (lead); menus are dark with an installed GTK theme, light only when the configured theme is missing (container sets Yaru without it): no change | - |
| 12 | nothing stopped a second shell on one home | 0f8bbee96 | instance_lock.rs | committed | open the app twice |

| A | a rename changed the path on disk only; a dirty tab over a deleted file autosaved it back | HEAD of claude/ext-sh | retargeting.rs, disk.rs an_edited_file_gone... | committed, real-app check running | rename and move in Files, delete in a terminal |
| B | drafts were written only by the 1 s quiet timer | 81dc3a818 | answering.rs text_typed_a_moment_ago... | committed, real-app check running | quit right after typing |