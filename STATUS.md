WORKING re-review, then final checks
17:44 UTC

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
| 14 | S2 | A thread made in a folded folder stays hidden | the folder was not unfolded for it | fixed ed0db040e |
| 15 | S2 | The active tab slides out of view when the tab strip gets narrower | the strip follows only a change of tab | fixed b86fb19a4 |
| 16 | S2 | Text typed right after sending, then the new-thread shortcut, lands in the old thread | the old web view keeps the keyboard; not traced | open |
| 17 | S3 | Middle click does not close a tab in the top strip | no handler | fixed b86fb19a4 |
| 18 | S3 | Deleting a folder closes the tabs of the threads it keeps | not traced | open |
| 19 | S3 | The chat/IDE divider position is lost on restart (same as develop) | not saved in the layout | open |
| 20 | S3 | With more than about 7 Spaces the header icons are cut off with no sign of more | header does not scroll or mark overflow | open |
| 21 | S3 | Native context menus stay light in dark mode | GTK menu theme is not told the app's mode | belongs to the platform crate |
