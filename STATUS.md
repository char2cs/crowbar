WORKING b (second message behind the discard question); a is done in d4b7710ab, rule fixes up to c44498c5b. Clippy on claude/ext-join failed on Linux too (8 errors), fixed in a5181deff (your 36e4649f22 may overlap)
2026-12-24T21:00Z

| fault | cause | fix commit | failing test | state | look at on a Mac |
|---|---|---|---|---|---|
| 1 | Uninstall had no confirm | 7051ed07a | header.rs uninstall_asks_first_and_says_what_goes (red checked) | done | the confirmation text |
| 2 | hold searched the active Space only | 00f6b685a | held.rs an_item_of_a_row_in_another_space... (red checked) | done | Discard in the Space library |
| 3 | main returned an error before any window | c045f7b9d | home_refusal.rs, halt_reason.rs | done, seen under Xvfb | read-only home |
| 4 | a closed chat tab's page is destroyed with its queue | none | - | same as develop: its desktop shell does the same; queued texts stay as stashed prompts | - |
| 5 | binding listed, no shell command | e70702166 | picking.rs (red checked) | done | Cmd+Shift+E in a browser tab |
| 6 | a failed root listing was stored as an empty one | 101c49cf9 8903cf890 | panel_loader.rs (red checked) | done | Files of a deleted folder |
| 7 | row menu lacked the hover verbs | 001ed77cb | row_menu.rs cases | done | chat and folder row menus |
| 8 | whole subtree reported held for a folder | f1cedae0c | dispatch.rs (red checked) | done | delete a folder with open threads |
| 9 | marks that did not fit were hidden (develop the same) | 6d33a4266 2935f5151 | space_marks.rs scroll and sideways swipe (swipe red checked) | done | more than 7 Spaces, trackpad swipe over the marks |
| 10 | offset ignored lines above the list; made-here threads were guessed from the listing | 570f348fc 74358a095 | tree_rows.rs (line-above red checked) | done | thread made here scrolls in, one made elsewhere does not |
| 11a | Parameter Hints switch read by nothing here | ed718d264 | catalog row count | done; the key is still listed in app/crates/protocol pane keys and app/panes (outside this unit) | - |
| 11b | welcome had no key handling | 5fb6473af d328bb571 | oobe view/keyboard.rs (held key red checked) | done, Enter seen under Xvfb | Enter and Escape on first run |
| 11c | UI Font Size | none | - | same as develop (lead) | - |
| 11d | light menus in dark mode | none | - | dark with an installed GTK theme; light only when the configured theme is missing (this container names Yaru without it) | - |
| 12 | nothing stopped a second shell on one home | 0f8bbee96 | instance_lock.rs (real-infra, ran in the GUI step) | done: says it already runs; does not raise the first window | open the app twice |
| A | rename changed the path on disk only; removals never reached the editors | 1717eaab5 dc6132d94 dcd858aad a90819508 | retargeting.rs, disk.rs folder and edited-gone, file_change.rs | done; rename and outside delete seen under Xvfb before the merge | rename and move in Files, delete a file or folder in a terminal |
| B | drafts written only by the 1 s quiet timer | 81dc3a818 | answering.rs text_typed_a_moment_ago... (red first) | done, type then SIGTERM seen under Xvfb; SIGKILL loses under 1 s, as develop | quit right after typing |
| discard toast (lead 19:31) | not located | none | - | OPEN: a matching work-at-risk refusal already raises no toast in modal_commands (existing test), so the toast comes by another route; needs the running git extension to trace | - |

Checks on a90819508 (merge of claude/ext-join c9ed74281):
- cargo fmt --all --check: pass
- cargo clippy --locked --workspace --all-targets --all-features -D warnings: pass
- cargo test --locked --workspace --all-features: 5177 passed, 0 failed, 102 ignored
- GUI step (xvfb, openbox, --ignored): 102 passed, 0 failed
- cargo machete: pass
- check-rust-rules, rabbyte comments and folders, check-cycles on the changed crates: 0 findings (run on the merge tree)

Flaky, not from this branch's edits: panehost a_refused_frame_leaves_one_warn_line failed 2 of 8 runs alone before the merge.

Review: one Sonnet reviewer, one re-review. Found: sideways swipe over marks switched Space (fixed); held Enter could open several folder choosers (guard added, but GPUI's X11 backend never reports a held key, so Linux is OPEN); empty folder lost after listing still read "empty" (fixed); a long function (fixed).
NOT reviewed by the reviewer: fault 10's store-driven part, A, B, the rules cleanup, later follow-ups and the merge resolution.

Also open:
- first-run keyboard focus is lost if the startup gate covers the welcome screen
- a non-empty folder that stops being readable keeps showing its old files
- the header now builds a mark for every Space each frame (the 500-Space test was removed)
- floating-window sidebars no longer scroll to a thread made here (main sidebar only)
- after a rename the tab loses its undo history
- red check not done for faults 3, 7, 11b keyboard and 12 by removing the fix

## round 2

| item | cause | fix commit | failing test | state |
|---|---|---|---|---|
| 1 header marks | every mark was built each frame | b991a6edd | space_marks.rs: builds only in view (500), only whole marks show, name stays whole; store: read only as far as asked (restored) | done |
| F1 discarded text came back | discard left the pane dirty, the quit flush wrote it again | 6ac7d222d | answering.rs discarding_on_the_way_out, now ends with App::shutdown (seen failing) | done |
| F2 rename onto an open unsaved file | the draft landed on the other file's key | 9b7904327 | retargeting.rs ..._onto_one_open... (seen failing) | done: the tab keeps the old path and says so |
| F3 draft write fails on rename | the pane moved anyway | 9b7904327 | retargeting.rs ..._cannot_be_written... (seen failing) | done |
| F4 autosave of a deleted file | reported as unreadable text at every pause | 9e0b30a74 | disk.rs autosaving_a_deleted_file... (seen failing) | done: named missing once |
| F2 a, b leftovers | a stored draft with no tab was overwritten; a clean tab was told its text could not move | ef850ebce | retargeting.rs a_stored_draft_with_no_tab... (seen failing); ..._live_document added (already held) | done |
| non-UTF-8 on disk (lead) | an edited file turning non-text was silent until the next autosave | 7ef3dad34 | disk.rs an_edited_file_that_is_no_longer_text_is_reported (seen failing) | done; told_gone stays: a dirty pane keeps its live view, so no existing state says it has already been told |
| 8 flaky panehost test | tracing cached a warn callsite as never enabled when another thread met it first | dd6057ca0 | refusals.rs a_refused_frame... failed 2 of 60 before, 0 of 360 after | done |
| rename during a save | the late answer marked the renamed tab saved | eae539054 | saving.rs an_answer_to_a_write_made_before_a_rename... | done for the tab; if the daemon applies the write after the rename the old file is still recreated: needs a conditional write (unit D3) |
| 2 to 7 | - | - | - | open for now |
