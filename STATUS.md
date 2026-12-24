WORKING full coverage run; all fixes and the lead notes up to 21:41 are pushed at 85b5901c4
2026-12-24T21:56Z

| fault | cause | fix commit | failing test | seen in app | state |
|---|---|---|---|---|---|
| 1 review comment anchors | thread held only line numbers | 79aafe827, review points and the lead note of 21:20 up to 42a878485 | review/placement tests, review_service_test.go | extension tests only, not clicked through in the app | fixed |
| 2 phone settings | settings for a sidebar, tab strip and browser pane the phone lacks | ee799cfca | appearance-settings, settings-dialog, mobile-shell tests | 390x844 (dialog and list) | fixed; Keybindings left shown |
| 3 chat list in browser | list existed only as the native phone page | ad2ca9acd, 4f274b149, later: New thread and Settings buttons | mobile-shell.test.tsx | yes, 390x844, incl. size 24 | fixed |
| 4 no-Space splash | browser was sent to the pairing screen, whose controls are native only | ef7be19bf | shell-landing.test.tsx | yes, 390x844 | fixed |
| 5 UI font size | setting reached only the ui-text utilities | 2f12560b6 | theme-tokens.test.ts (token only) | computed sizes in vite | fixed (rows follow too, 7d048e71d); composer text, attachments, breadcrumb, markdown editor left to WB |
| 6 hunt | chat list unreadable (found and fixed, 4f274b149) | - | - | 390x844 and 820x1180 | done; unfixed items listed below |

Left after the hunt (390x844):
1. Edits cannot be saved by touch: Open IDE, Files, open a markdown file, view source, type. Auto Save is off by default and there is no save control.
2. Images do not preview: open a .png; it opens as raw text. There is no image viewer in the web app.
3. HTML preview: open an .html file, press Preview; toolbar and tabs are gone, the way back is Files and picking the file again.
4. The phone IDE screen has no tab strip: several open files are switched only through Files.
5. Markdown preview: tapping a link only offers "Edit link" (markdown editor area).
6. Keybindings stay in phone settings: they work with a hardware keyboard.
7. The web app has no way to add a space, so the empty screen only says there are none.

Lead note 21:41: points 2 and 3 are in 42a878485 (cap 200 bytes per stored line, so an anchor stays near 9 KB; each file read once per listing; resolved threads only when asked: the page shows them, the agent tools need include_resolved or a thread id).
Boot bundle: P1 had pushed it over budget (580535 vs 570000); fixed in 27f19ebcf, now 567347. The join tip at 21:43 measured 584276, so it needs that commit.
