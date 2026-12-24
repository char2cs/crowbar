FINISHED 91c560845
2026-12-24T16:42:09Z

# UI-1 report

Branch claude/ext-ui1, base 886360d03f, last commit 91c560845. No pull request.

## Lead notes (claude/ext-ui1-lead)
Faults 10 and 11 and the 19:00 UTC freeze note were read and followed. Open: 11 (not drawn in app/desktop) and one re-review finding in the space library (below).

## Per fault (cause, fix, test that failed first)
1. Two x. Cause: the app's dismiss (deletes only the failure notice) was drawn beside the extension's Discard. Fix: no dismiss when the owner's buttons draw an x; a failed thread row's right-click menu has "Remove". Tests: a_row_its_owner_can_discard_draws_no_second_x, a_failed_thread_without_an_x_of_its_own_answers_a_right_click, each_row_kind_gets_its_menu_in_order.
2. Stale reason. Cause: the chat reads the thread.create operation's error, the row read folder.state.reason. Fix: the row reads the operation's error when the thread has a failed one. Test: a_failed_folder_shows_the_reason_of_its_threads_latest_attempt.
3. Tooltips. Added for retry, dismiss, full reason, Remove, Thread, repo menu, fold, Keep, space dots, repo mark. Tests: every_control_and_the_reason_of_a_failed_row_say_what_they_are, every_icon_button_of_a_row_says_what_it_does, the_dismiss_x_says_what_it_is, the_undo_button_says_it_keeps_the_row, the_dots_of_a_space_row_say_what_they_open, the_repo_mark_says_what_a_press_does.
4. "New thread" italic in the hold. Cause: the held row read row.label, the failed row drew operation.label. Fix: Row::shown_label is used by both and by the hold. Test: a_held_row_is_named_as_it_was_drawn.
5. Row left after its thread is deleted. Causes: the daemon keeps the failed thread.create operation until it restarts, so the app still drew the row as that thread (hidden right after Remove, or offering Retry); and failed rows had no click. Fix: a failed folder whose thread record is gone ignores that operation, offers no retry action, is not dimmed and folds on click. Tests: a_failed_folder_whose_thread_is_gone_offers_no_retry, only_a_failed_row_without_a_thread_answers_a_click. The first cause was found only in the real app.
6. Library pushed content off. Cause: the row was shifted by the 110 px rail without narrowing. The slide is meant (develop's desktop shell has it, with a test "never resized"). Fix: keep the slide, narrow the content; the drawer (narrow window) also leaves room. That "never resized" assertion was changed. Tests: the_shifted_shell_keeps_the_content_inside_the_window, a_narrow_drawer_keeps_inside_the_window_beside_its_rail.
7. Banner. Cause: Retry's box stretched to the text height; the title took the menu label with its ellipsis. Tests: retry_and_dismiss_share_one_centre_line_however_long_the_reason, an_action_the_daemon_keeps_no_operation_for_is_shown_by_the_shell.
8. Page colour jumped. Cause: ground colour came from one end only. Fix: mixed by the same share as the tint. Test: a_sidebar_panel_s_page_blends_its_colour_in_step_with_a_space_switch.
9. No change. The mark is drawn natively and at the base the tab's tooltip already says "Read-only: this branch is locked" (seen in the app).
10. Stuck "0" under a dialog. Cause: the held row drew count and undo for a hold that waits for confirmation. Fix: count, undo and bar only while counting down. Test: a_row_held_for_an_open_dialog_neither_counts_down_nor_offers_undo.
11. Left alone: not drawn in app/desktop. app/panes formats it twice (composer/attach/staged/attach-staged.ts sizeLabel rounds up to 1 KB; composer/plate/attachments/attachment-size.ts says bytes).

## Where to look on a Mac
| Change | Where | Must be seen |
|---|---|---|
| 1 | new thread on a branch that cannot be made (release/x while "release" exists) | Retry and one x; right-click: Remove |
| 2 | chat's Retry on that thread, failing differently | row tooltip and chat show the same new text |
| 3 | hover each row button and the reason (about 2 s) | a tooltip each, full reason |
| 4 | press that x | branch name stays, upright |
| 5 | delete the thread, do not restart | folder row with reason and only x, not dimmed |
| 6 | click the space name with tabs open | chat/terminal/code buttons stay in the window |
| 7 | Import a Repo with /tmp | "Import a Repo: Not inside this Space", Retry and x level |
| 8 | swipe Spaces with an extension panel open | panel page colour fades with the rest |
| 10 | repo row, Delete Repo | dialog open: row shows its name only |

## Screenshots (Xvfb + xfwm4, real daemon with the git extension, before = base)
Light and dark. Before: two x, orphan rows offering Retry, "Import a Repo…:" with x lower than Retry, chat buttons cut off with the library open, held row "Untitled chat" italic. After: all gone; nothing cut or overlapping seen. Under software rendering tooltips took up to about 5 s to appear.

## Checks on 91c560845
All run on 91c560845, all passed:
- cargo fmt --all --check
- cargo check --locked --workspace
- cargo clippy --locked --workspace --all-targets --all-features -- -D warnings
- cargo test --locked --workspace --all-features: 5120 passed, 0 failed, 101 ignored
- the "GUI tests (Linux)" step of rust.yml (openbox, Xvfb): 101 passed, 0 failed
- cargo machete
- check-rust-rules.sh on app, sidebar, sidebarview, store: 0 findings
- rabbyte comments and folders, check-cycles.py on the same four: 0 findings
The base had 0 rule findings in these crates.

## Reviewer (one Sonnet subagent, then one re-review)
First pass: (a) library rows had a dead menu, fixed; (b) drawer pushed off a narrow window, fixed; (c) the thread.create reason beats a later folder reason, kept so row and chat agree; (d) repo mark had no tooltip, fixed.
Re-review: one real fault is left open. In the Space library, Discard (x) on a row of another Space does nothing: hold_then in sidebarview/src/sidebar/row/dispatch/held.rs only searches the active Space. That file is unchanged from the base, so Discard was already dead there; with the dismiss x gone (fault 1) it is now the only x on that row. "Remove" in the row menu works. Likely fix: take the row and subtree from listed_row_anywhere (dispatch/menu.rs). Not fixed, because the task allows one re-review. No other faults in the fixes.

## Other faults seen, not fixed
1. The row's Retry on a failed new-branch thread is always refused ("Failed to run git.retry: the folder's thread retries its own setup"); only the chat's Retry works. This is the most important one.
2. Retrying from the chat can then fail with "a folder that holds threads keeps its path" (daemon or git extension).
3. The daemon leaves a deleted thread's thread.create "failed" until restart.
4. After the thread is deleted the row shows the folder's stored reason, which can be older than the last attempt's.
5. A failed row that still has a thread does nothing on a plain click.
6. A locked file tab's tooltip lists "README.md" twice (name and path).

## Choices made
Tooltip words follow develop ("Remove X", "Thread X", "Retry X", "Keep", "Dismiss", "Collapse X"). Menu entry is "Remove". The library keeps its slide. Faults are one commit each, plus follow-up commits (test expectation, rule and clippy fixes, one real-app fix for fault 5, three review fixes).

## Not run
Screenshots were taken before the last rule-fix and review commits; tests cover those. Fault 10 was seen in dark mode only. cargo doc and cargo deny were not asked for and not run. Swipe was not tried by hand in the app (test only). The library menu, narrow drawer and repo mark tooltip were checked by tests, not screenshots. No app/panes, api or extensions checks: unchanged. Not merged: later commits of claude/ext-dm1.
