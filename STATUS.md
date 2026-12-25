FINISHED 0ae64dfef (3 points in; drag points A and B; failed repository row shows its reason; 5305 passed, 0 failed, 102 ignored; GUI 102; rules clean)
2026-12-25T03:41Z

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
| discard toast (lead 19:31) | see round 2 | none | - | not reproduced, see below | - |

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
- floating-window sidebars no longer scroll to a thread made here (main sidebar only)
- after a rename the tab loses its undo history
- red checks for faults 3, 7, 11b keyboard and 12: done at 21:13 by breaking each fix; all four tests failed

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
| 2 discard toast | not located | none | - | NOT REPRODUCED: engine built with the git extension, real app under Xvfb, one uncommitted file, x on the row. Sidebar route and Space library route: only the git question appears, no error toast (screenshots every 0.5 s across the end of the hold on the sidebar route). The daemon records git.discard as failed, forbidden, "work-at-risk 1 uncommitted file". Nothing changed. Need the route that showed it |
| clean tab follows a rename (lead 20:30) | a stored draft at the new name held every tab back | d4b7710ab | retargeting.rs a_clean_tab_follows... (seen failing) | done |
| save of a deleted file, rename during a save | handed to unit D3 (lead 20:38) | fea07e9c4 reverted by 4c5a326e6 | - | not mine; see "For D3" |
| clippy on claude/ext-join (lead 20:42) | 8 errors on Linux: 3 deprecated ScrollWheelEvent, 1 type_complexity, 2 missing semicolons and their follow-ons | a5181deff | clippy | done |
| source rules (lead 20:46, 20:55) | magic number 1024, fn count and length in files of mine | ca5909576 c44498c5b | check-standards | done for files of mine; events/stream keeps 7 files (accepted). Other findings in check-standards are in files this unit did not edit |

For D3 (conditional write): a manual save of a file known to be gone should ask before creating it. fea07e9c4 (reverted) is a working shape: save() sends a request when the pane was told it is gone, the shell asks "<name> is gone from disk" / "Create It Again", and agreeing calls found() then write(). If the daemon applies a write after a rename, the old file is recreated: only a conditional write closes that.

Checks on 3a43f7e47 (tip of claude/ext-join at 21:13, which holds all of claude/ext-sh):
- cargo fmt --all --check: pass
- cargo clippy --locked --workspace --all-targets --all-features -D warnings: pass
- cargo test --locked --workspace --all-features: 5205 passed, 0 failed, 102 ignored
- GUI step (xvfb, openbox, --ignored): 102 passed, 0 failed
- cargo machete: pass
- check-standards --changed origin/develop: fails overall, on findings outside files of this unit (last run at c44498c5b)

Mac list, code items: held Enter stays open on Linux (GPUI's X11 backend never reports a held key; an app-side fix would need a new guard state, so none was added); the parameterHints key in app/crates/protocol and app/panes is outside this unit; a second copy says Crowbar runs and does not raise the first window. The other code items went to unit JC.
Review: the round 2 commits were not reviewed by a subagent of this unit; the lead reviews them.

## conditional write, desktop half (lead 21:22 to 22:42)

All pushed. Steps 1-5 and review faults 1-10 done, each with a test; the lead's later notes on them taken.

- A save and an autosave name the version held in Document; `document_changed` re-reads the file, so the existing "changed on disk" warning or the "gone from disk" question takes over. The base is the newest disk state the person was told about; a later change is told again.
- One write per document; every pane waiting on it is answered or takes over.
- A restored draft keeps its version (editor::Draft gained an optional `version`).
- "Create It Again" looks at the disk first; a file that is back is treated as changed.

Paths that write without baseVersion:
- Save As, only after a read found nothing at that name. Anything there (file, folder, unreadable, not text): no write, "<name> already exists" under the typed name, the prompt stays. A daemon that does not answer is a failed save. The instant between that read and the write stays open.
- "Create It Again", only after a read just found the file still gone.
- A tab with no known version: a draft stored before this change whose file is gone, or an engine or file that answers no version.

Pop-outs: the app builds one EditorPanes (compose/assembly/part/children.rs), so pop-outs share the pending writes. Not driven in the app.

Step 6, seen under Xvfb on 0315d5ead: typed, changed outside: "a.txt changed on disk" and only the save after it overwrote; deleted outside: Cmd+S asks, "Create It Again" wrote the file. NOT seen in the app: two tabs on one file, and a pop-out on the same file (unit tests only).

Not solved: a rename in the middle of a save followed at once by a second save in the same pane is queued behind the old one; a file that returns between "Create It Again"'s read and its write is overwritten.

Checks on f1a8b655c:
- cargo fmt --all --check: pass
- cargo clippy --locked --workspace --all-targets --all-features -D warnings: pass
- cargo test --locked --workspace --all-features: 5256 passed, 0 failed, 102 ignored
- GUI step: 102 passed, 0 failed
- cargo machete: pass
- check-standards --changed origin/develop: only folder-count findings are left (the accepted 7-file folders, gradient, themepicker, and extensions/git/internal/status with 7)
- clippy for platform and webview on aarch64-apple-darwin (type check only) passed at the rule-findings commit; the macOS tests there have not run


Save As (lead 22:58), tests: save_answers.rs what a read says about a name; closing/saving.rs taken name keeps the prompt, free name writes, a quit waits at a taken name and Escape cancels it. A file open in another tab with unsaved text is refused as before; one without is caught because it exists. Checks on this tip: fmt, clippy, 5261 tests passed, 0 failed, 102 ignored; source rules: folder counts only. GUI step 102 passed, 0 failed, and machete pass on this tip too. Not seen in the app.

Lead 23:12, both done: a look that fails (daemon gone, refused, server error) is a failed save with its own words, the box and a pending close stay; "already exists" only for a file, not-text or too-large. A directory answers the read with a plain 500 from the engine, so it also reads as a failed save (nothing written). Fmt, clippy, 5264 tests passed, 0 failed, 102 ignored. Source rules: two findings in files of the join that this commit does not touch (shell_commands.rs 13 functions, keymap_settings.rs:337 else).

Lead 23:20 (keyboard after the focused terminal ends), done: when the element with the keyboard goes away, the focused pane of that window takes it (main and pop-out); a chat heir is unchanged and nothing moves while something else holds the keyboard. Tests in terminal_life.rs (focused exit, background exit, editor heir); the floating-window test now expects the remaining terminal to take it. This also applies when a box or menu goes away without handing the keyboard back. On Linux a focused terminal keeps Ctrl+W for its shell, now in a pop-out too, as in the main window. Fmt, clippy, 5267 tests passed, 0 failed, 102 ignored; not seen in the app. Source rules: two findings left in files of the join not touched here.

Lead 23:33. The reviewer's question: yes, it could put keys into a terminal nobody meant (a rename box, name box or search field closing gave the focused pane the keyboard). Narrowed, test first (a_box_that_closes_hands_no_keyboard_to_a_terminal): the pane takes over only when what lost the keyboard was a terminal's or editor's own focus. This replaces the "box or menu" sentence above.
Checks on this tip, which holds 7226d3900d: fmt, clippy -D warnings, 5268 tests passed, 0 failed, 102 ignored, ignored GUI tests under Xvfb 102 passed, machete: all pass. Source rules: three findings in files of the join (shell_commands.rs 13 functions, keymap_settings.rs:337 else, webview/tests/dialogs/alert_level.rs test-orphan), not touched here.

Lead 23:35 (blocker), done as written; this replaces both keyboard paragraphs above. on_focus_lost returns to the window root only (main and pop-out). The keyboard is handed on only by close_terminal (on_terminal_session now takes the window) and the Close Tab command, and only when the closing pane held it, read before it closes. Tests: the three existing cases; a sidebar name field confirmed and cancelled, and a box whose handle is simply dropped (what a frame removing its row does), leave the terminal unfocused. The Create Space box has no test of its own here: nothing runs on its closing any more. The tab's close button does not hand on.
Checks on this tip (it holds the newest claude/ext-join): fmt, clippy -D warnings, 5271 tests passed, 0 failed, 102 ignored, GUI tests under Xvfb 102 passed, machete: pass. Source rules still report findings in files of the join that this unit did not change (shell_commands.rs 13 functions, keymap_settings.rs:337, webview alert_asking.rs and tests/dialogs/).

Checks on exactly 579e81961eaf5e8542b77dda173e9eb7c88628c1 (lead 00:00): cargo fmt --all --check pass; clippy --locked --workspace --all-targets --all-features -D warnings pass; cargo test --locked --workspace --all-features 5271 passed, 0 failed, 102 ignored; the whole ignored GUI set under Xvfb (keyboard, terminals, pop-outs, dialogs, save included) 102 passed, 0 failed; cargo machete pass. check-rust-rules not part of this run (JC has it).

Git extension and kill-write checks on 579e81961eaf5e8542b77dda173e9eb7c88628c1 (lead 00:03), after `make artifacts`:
- make -C extensions/git verify: exit 0; 375 package results ok, 0 failures
- make -C extensions/git extkit (engine with the bundled seed): exit 0; PASS, 17 subtests reported passed; OffOn and KillWrite skipped by extkit itself ("step would reinstall a bundled subject")
- go vet -structtag=false ./... in extensions/git: exit 0
- make -C extensions/git ui-lock-verify: exit 0
- make -C api flows-killwrite: exit 0; 12 package results ok, 0 failures

Lead 00:54 (file of a deleted thread):
1. Done: store::Error has ThreadGone and ThreadNotLoaded with the two sentences, no prefix, no ids; title unchanged. "Gone" only once every host has been heard; otherwise "not loaded yet" (so an unreachable paired host gives the second sentence). Nothing is written.
2. In the main window the pane keeps its text after a refused save and after Cancel (tests). The blank pop-out seen on the Mac was NOT reproduced or explained here: no test floats the pane, and I changed nothing for it. Open.
3. Done: the fake refuses with ThreadGone once the chat departed; closing/saving.rs: Save on close, Save before quit, save then Cancel: text kept, one toast, nothing written; Discard lets a waiting quit go on. These fake the departure in the document source; they do not remove the thread from the sidebar data.
Checks: fmt, clippy -D warnings, 5281 tests passed, 0 failed, 102 ignored, GUI set 102 passed, check-rust-rules 0.

Lead 01:00 (point 2, desktop case): LEFT OUT, not small. A file pane created or re-read after its thread has left stays in PanePhase::Waiting and never shows its stored draft. The draft's key is the thread's workspace plus the path (keying.rs key_of), and the workspace is unknown once the thread is gone; a new pane has no key of its own. Showing it needs either a kept thread-to-workspace record or a search of the drafts by path, which can pick the wrong one. Host files (absolute paths) need no workspace and are the only part that would be small. The text stays in the stored drafts. Points 1 and 3 are in 29aa3374b.

Lead 01:20 (failed row's reason):
1. Done for the thread list and the other-spaces list: the reason has its own lines under the title (one line when very short, else three, ellipsis and the same tooltip for the rest). Title, "failed", Retry and x unchanged. The space-level operation line already wraps. Tests: row at 180 and 250 px. Not checked: UI size 24 and the narrowest sidebar in the app; there the engine's sentence may run past three lines and be completed only by the tooltip.
Screenshot under Xvfb, default width, claude not on PATH: a grey "New thread" line with red "failed", a retry arrow and x; below it, on three lines and complete: "Crowbar couldn't find the claude command on this machine. Install it and make sure it's on your PATH, then try again." The chat beside it shows the same sentence in a card.
2. Retry: the row never showed that it was working again (screenshots at once, 0.4 s, 0.8 s and 4 s; a running state shorter than that could be missed). It did change, to a DIFFERENT reason: "newthread: the owner returned a folder it does not own". So a retry of a new thread fails for an engine reason unrelated to the missing program (engine frozen, not touched; folder was not a git repository, git extension installed). Nothing added for a local "working" state.
3. Web/phone page (app/panes): no failed row there; a failed operation is a toast "<label> failed" with the full reason (components/layout/operations-watcher.tsx).
4. An agent that is not installed can be chosen and sent to; no hint before sending was seen (the picker's own entries were not inspected). Afterwards the chat says the command could not be found. develop: the same text after a failed spawn (lib/spawn-error.ts); no pre-send hint looked for beyond that.
Checks on 6d169d772: fmt, clippy -D warnings, 5286 tests passed, 0 failed, 102 ignored, GUI 102 passed, machete, check-rust-rules no findings.



## Device connections: why nothing listens (lead note 01:52, fix c33026a58, joined with ext-join at 07b4e909c)
- The error was already on the wire (`error` in the /v1/access answer); the native shell dropped it. No engine change.
- develop: the web page shows only the failure of an action (switch, revoke), not the stored error, so a port taken at start shows nothing there.
- Now: the engine's own sentence stands under "Allow device connections" (in place of the "Off..." line) and is gone once it listens. A refused change still toasts, and the state is read again.
- Seen under Xvfb with a python socket holding 3737: switching on (sentence and toast), freeing the port and switching on (sentence gone, "Listening on" shown), and starting the app with the switch saved on and the port held (switch off, sentence shown).
- Not tried in the app: typing a different taken port into Listen address.
- Tests are at the settings state and store level (the text the row draws), not a rendered-view test.
- Checks on 07b4e909c: fmt, clippy -D warnings, workspace tests, GUI tests, machete all passed. check-standards (with check-rust-rules) is clean on 07b4e909c too.
- Late: due 02:15, pushed about 02:18.

## Failed row: reason height (lead note 02:43, fix on 0ee376993)
- Cause: a fixed 3 lines. Now the line count comes from shaping the reason at the row's width in the UI font (row_kinds/operation/reason_fit.rs), the one owner for the tree, the window rows and the tail. A short reason takes 1 line.
- Very long reasons (git output) stop at 12 lines with "…"; the whole text is in the tooltip on the reason, as before.
- Tests: red first (reason box stayed 48px at 250); then 250 and 294 wide, font 24, a short reason, and the next row starting right after the reason at font 15 and 24.
- Under Xvfb (no agent installed): at the default width the whole sentence stands in 3 lines under "New thread", with the "+ New thread" row right below it. Not seen in the app: 250 wide (dragging the separator by script did not resize) and UI size 24; both are covered by the tests only.
- Checks: fmt, clippy -D warnings, workspace tests, GUI tests, machete, check-standards clean.


## Drag beside a failed thread (lead note 02:46), on 6d24d4aa4
- Cause (not the row pitch): the drop position was counted without any row that has an operation, although a failed thread with a record holds a place in the engine's order. So a drop did nothing or landed above the failed row. The failed row also took no drag events, so the line stayed where it was last drawn.
- Now: rows the engine holds are counted; a failed row is a Before/After target (never Into) and draws the line; a running row shows no line.
- Tests red first: the plan is the same with and without the failed start (store); a row released on a failed row is sent Before/After it (view); drop modes for a failed row.
- Seen under Xvfb: between the failed row and the thread below it, and above a failed first row; both landed where the line showed. A failed last row is covered by the After case in tests only.
- Edge left: a failed create with no thread record yet (it always sorts last): a drop After it lands before it.
- Checks: fmt, clippy -D warnings, workspace tests 5300/0/102, GUI 102, machete, check-standards clean (before the join).


## Review points (lead note 02:59), on 04ed959f6
- The tail now measures at the depth it draws (one constant for the +1); the row truncates only at 12 lines; measured lines are kept per (reason, depth, width) in one place (ReasonLines), emptied when the data or the font changes, and at most 4800 characters are shaped.
- Tests: the row below starts right after a long reason in the tail; a second pass over 20 failed rows measures nothing.
- Checks: fmt, clippy, tests 5303/0/102, GUI 102, machete, check-standards clean (before the join).


## Failed repository row and drag points A, B (lead notes 02:51, 03:10), on 0ae64dfef
- A failed top folder an extension owns keeps its row and now shows its reason under the name (same element, same measured height, same owner). ⋯ stays; no x and no thread button (they already follow from the row). Retry is still whatever the store and owner give it.
- "The accessible name says it too": not done. The native sidebar sets no accessible names at all, so there is nothing to extend.
- A: a row the engine does not hold yet (Place::Waiting) offers only "above the first of them". B: has_place looks a folder up as folder_drop does (also by owning thread).
- Tests red first for all three.
- Checks: fmt, clippy -D warnings, workspace tests, GUI tests, machete, check-standards clean.
- Seen under Xvfb (after the push): with a repository's .git moved away the row reads name, branch, "not a git repository", with ⋯, no x, no thread and no import button; with .git back it is ordinary again. The engine noticed both only after the app was restarted (not within the ten seconds I waited); that is engine-side.
- Late: due 03:35, pushed 03:37.
