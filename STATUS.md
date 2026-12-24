FINISHED 6b58ffd9b
2026-12-24T17:02:03Z

# PW-1 report

Last commit: 6b58ffd9b on claude/ext-pw1. No LEAD.md change after the 16:20 UTC note.

## Needs your call (two points)

1. Theme drag in a popped-out window. Its panel background still changes on release, like the rest of that window: a popped-out window never previews a dragged theme (also true on base). I read "follows live, as the rest of the window does" as satisfied. If you meant that pop-outs should preview the drag too, that part of fault 5 is NOT done.
2. RevealFolder asked for from a popped-out window shows nothing anywhere: its sidebar has no Chats tree. Where it should show is a product decision; not changed.

## Faults

1. e7ab0be4b. Cause: the store planned a command from Follower::MAIN and the active Space; the shell's `when` check used the main Space. Fix: the shell passes the window's follower and tab Space; the command is planned for that window's thread and Space. Failed before: a_shortcut_runs_against_the_thread_of_the_window_it_was_pressed_in (posted t1 instead of t2).
2. 4de00c981, 6b58ffd9b. Cause: a follow-up carried no origin and was applied to the window with the keyboard; a tab open also resolved against the shown tab. Fix: the plan carries the window and its thread, the outcome comes back as AskedFrom, the shell places it by that thread's tab, else by the window. Dialog follow-ups go to the main window. Failed before: a_late_panel_shows_in_the_window_that_asked_or_the_one_its_tab_returned_to, a_late_tab_opens_beside_the_thread_of_the_window_that_asked, a_dialog_s_follow_up_stays_in_the_main_window_after_the_user_moved_on.
3. bdb83f0b1. Cause: one page id per panel, and a filter that let only the keyboard's window show it. Fix: the page id carries the window, the filter is gone, a closed window's pages are destroyed, the hidden-page pool is per window. Failed before: each_window_keeps_its_own_page_of_a_panel_while_both_show_it.
4. 9d109a5bc. Cause: status changes reached panels through the main window's host. Fix: each panel takes the host of its window's thread's Space, also when a popped-out tab focuses another chat. Failed before: a_popped_out_panel_stands_as_the_host_of_its_thread_s_space_does; a_popped_out_panel_follows_the_host_of_the_chat_focused_in_its_tab (failed before its half of the fix).
5. ab4e7078f. Cause: a held theme skips the pane sync, the only path for the sidebar ground. Fix: during a drag only the panel pages of the main window are repainted; theme tokens still wait for the release. Failed before: a_sidebar_panel_s_page_takes_the_dragged_ground_before_the_release.

725ffae1d is a split of the new code to meet the rust rules; no behaviour change intended.

## Follower::MAIN and extensions (non-test code)

- store_commands.rs target_of: wrong, fixed.
- modal_commands.rs (row_opening, post_row_item), modal_commands/closing.rs (modal close, modal_gone): right. Extension row items and dialogs exist only in the main window; a popped-out sidebar lists only Files and extension panels.
- modal_commands/following.rs (new): right, a dialog belongs to the main window.
- shell_pane_source/file_icon.rs: extension icon theme read through the main window. Right with one host; with several, popped-out tabs get the main host's icon theme. Not changed.
- compose/sync.rs, compose/assembly/part/children.rs, pips/seating/pip_seat.rs fallback: right, they are the main window itself.
- shell_commands.rs, new_chats.rs, new_thread.rs, folder_import.rs, first_run, settings readout, automation snapshot: core shell on the main window, not on behalf of an extension.
- store panel_state.rs, store.rs: define the main follower. sidebar_opening.rs, seeding.rs: test and fake code.

## Checks on 6b58ffd9b

- cargo fmt --check, check, clippy -D warnings, machete: pass. rustdoc -D warnings (extra): pass.
- cargo test --workspace --all-features: 5112 passed, 0 failed, 101 ignored.
- GUI tests step (Xvfb, openbox, lavapipe): 101 passed, 0 failed.
- check-rust-rules, rabbyte comments and folders, check-cycles on app, store, panehost: 0 findings. No suppression, baseline or dependency changed.

## Seen in the real app (Xvfb, xfwm4, engine with the git extension, fake claude)

The app was built with the automation feature but driven with xdotool, since the driver only reaches the main window. The app runs were on the code up to ab4e7078f; the later split and dialog fix were not re-run in the app.

- Two worktree threads, one popped out: Changes live in both, each on its own branch, light and dark.
- A file clicked in each opened its review in its own window. Selection and scroll stayed per window.
- Commits from both landed on their own branches (commit-from-popout, commit-from-main).
- The extension's one shortcut (mod+3) worked in both.
- Pop-out closed with a commit still running: tab returned, commit finished, main panel untouched.

## Not run or not shown in the app

- Late ShowPanel / OpenTab, several hosts, and the live theme drag: tests only. The git extension gave no slow follow-up to trigger, only one host was set up, and the theme picker is hidden under the panel page.
- macOS, CI itself, cargo deny.

## Choices made

- A late result follows the asking thread's tab, so if it was started in the main window and that tab was popped out meanwhile, it shows in the pop-out.
- A command's Space is its thread's, else its tab's.
- Two hidden panel pages are kept per window.

## Review (separate Sonnet agent, one re-review)

1. Pop-outs do not preview a dragged theme: kept, see point 1 above. The reviewer's brief from me left out "as the rest of the window does", and without those words it calls this unmet.
2. Dialog follow-up followed the keyboard: real, fixed.
3. Dialog pages lost status updates: rejected (they are in the panel map); the reviewer withdrew it.
4. RevealFolder from a pop-out does nothing: open, see point 2 above.
Re-review found no new fault.

## Other faults seen, not fixed

- Extension shortcuts are bound from the main window's Space host only: with several hosts, a command that exists only on the pop-out's host is not bound. Read from code; bears on fault 1.
- Also on base: the theme picker draws under a sidebar extension page and is clipped by the chat page; a new pop-out is an empty outline until resized; the git branch card stays white in dark mode.
- Not compared with base: mod+b does nothing while the chat composer has focus (both windows); the log shows "a page was not answered: frame is 394589 bytes, the limit is 262144" with a 31-file review.
- The locked main branch offers no commit box.
