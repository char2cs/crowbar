FINISHED 6dd84525c
17:48 UTC

| # | Sev | What a user sees | Cause | State |
|---|---|---|---|---|
| 1 | S2 | A new thread row is out of the visible part of the sidebar and stays there | nothing scrolled the list to a new row | fixed, follow-up e46117ade |
| 2 | S2 | Theme picker is cut off where it lies over an open chat (seen under Xvfb) | the chat page keeps painting over the card although its window is shaped away | belongs to the web view crate |
| 3 | S2 | A shortcut rebound to Shift plus a digit or symbol does nothing while a web page has focus | pages spelled the chord differently from the shell | fixed d6d99f3e7 |
| 4 | S2 | "Pick element in browser tab" shortcut does nothing | no shell command behind the listed binding; the dispatcher it needs (shell_commands.rs) is being changed by UI-1 | belongs to UI-1 |
| 5 | S2 | A Space whose folder is missing is not explained (Files says the folder is empty) | load error not shown; engine error names the agent program | open |
| 6 | S3 | Dark mode: selected segment of a switcher cannot be told apart | same colour as the track | fixed 735514db2 |
| 7 | S3 | Settings "Tab list" value is truncated | control too narrow | fixed 610d4b35e |
| 8 | S3 | UI Font Size scales only part of the text | to be found | open |
| 9 | S3 | Delete Space dialog does not say what is kept or stopped | dialog text | fixed cbcd060ce |
| 10 | S3 | A second copy of the app gives a black window | to be found, probably same as develop | open |
| 11 | S3 | Welcome screen ignores the keyboard | to be found | open |
| 12 | S3 | Parameter Hints switch has no effect (not verified) | nothing reads the setting | open |
| 13 | S2 | A new folder is created with its name field out of view | the list was not scrolled to it | fixed 1e0359759 |
| 14 | S2 | A thread made in a folded folder stays hidden | the folder was not unfolded for it | fixed ed0db040e, follow-up 6dd84525c |
| 15 | S2 | The active tab slides out of view when the tab strip gets narrower | the strip follows only a change of tab | fixed b86fb19a4 |
| 16 | S2 | Text typed right after sending, then the new-thread shortcut, lands in the old thread | the old web view keeps the keyboard; not traced | open |
| 17 | S3 | Middle click does not close a tab in the top strip | no handler | fixed b86fb19a4 |
| 18 | S3 | Deleting a folder closes the tabs of the threads it keeps | not traced | open |
| 19 | S3 | The chat/IDE divider position is lost on restart (same as develop) | not saved in the layout | open |
| 20 | S3 | With more than about 7 Spaces the header icons are cut off with no sign of more | header does not scroll or mark overflow | open |
| 21 | S3 | Native context menus stay light in dark mode | GTK menu theme is not told the app's mode | belongs to the platform crate |
| 22 | S3 | Ctrl+B does not hide the sidebar while the chat composer has focus (same as develop, the editor uses it for bold) and is not listed in Keybindings | editor handles the key first | open |
| 23 | S3 | Ctrl+N does nothing visible while an empty IDE pane is open (same as develop) | counted as IDE focus | open |
| 24 | S3 | The sidebar can still scroll and unfold once for a thread made elsewhere that was the latest one added, when it is first selected | the sidebar infers new rows from the listing | open |
| 25 | S3 | A row brought into view can end up below it while a Space notice or operation line sits above the list (by reading, not seen) | those lines are not counted in the scroll position | open |

Totals: 25 found; S1 none. Fixed: 1, 3, 6, 7, 9, 13, 14, 15, 17. The rest are open or belong elsewhere.

## Last commit
6dd84525c on claude/ext-hs (base c5d9c1dc3b). 19 files. No file overlaps with claude/ext-ui1, ext-mv1, ext-pw1. No claude/ext-hs-lead branch appeared.

## Checks on 6dd84525c
| Check | Result |
|---|---|
| cargo fmt --all --check | pass |
| cargo check --locked --workspace | pass |
| cargo clippy --locked --workspace --all-targets --all-features -D warnings | pass |
| cargo test --locked --workspace --all-features | pass (5114 passed, 0 failed, 101 ignored) |
| GUI test step of rust.yml (Xvfb, openbox, lavapipe) | pass (the 101 ignored: all passed) |
| cargo machete | pass |
| check-rust-rules, rabbyte comments, rabbyte folders, check-cycles on panehost, settings, settingsview, sidebar, sidebarview, viewtabs | pass, 0 findings |
| app/panes (a page test changed): eslint, knip, tsc, prettier, vitest (10446 tests) | pass |
| test:coverage, lint:doctor, flow journeys, macOS | not run |

Base failures seen: none.

## Review
One separate reviewer read the whole diff, then re-reviewed the fixes once.
First pass: shortcut change broke default chords on German and French layouts (reverted, redone in the page script); recorder and matcher disagreed (same fix); sidebar followed any unmet row and took a loading tree as first listing (fixed, see row 24 for the rest); unfold could clamp the scroll (fixed in the re-review round); lines above the list not counted (open, row 25); middle click during a held tab (fixed); a weak test (fixed).
Re-review: the middle-click guard was missing from the commit, pages tried Space shortcuts before the recorded one, the folded-folder test did not exercise the case (all three fixed in 6dd84525c, each with a test that failed first). Those last fixes were checked by tests and in the app (folded folder), not reviewed again.

## Checked in the running app (Linux, Xvfb, xfwm4, fake providers)
First start; new thread from shortcut and folder button; new folder from menu, scrolled and folded; rename; folders nest, collapse, restore; sidebar scrolled, search; tabs open, close others, reopen, reorder, split, narrow window, middle click, restart restores; settings pages, keybinding capture and conflicts; theme light, dark; dialogs Escape and Enter; Space create, rename, delete, missing folder; maximise; second process.
Not covered: macOS, pairing with a real device, notifications, unsaved-file prompts on close, sidebar on the right with a long list.


## Notes
- One file outside app/desktop was changed: app/panes/src/__tests__/entries/buffer/shell-rich-editor.test.tsx, the only test that runs the page bootstrap script.
- In the hand-run app, chats started the installed claude command instead of the fake one (the app's engine found it despite PATH). It ran with an empty temporary home and no credentials, and no prompt was taken in those cases seen. The automated test steps are unaffected.
