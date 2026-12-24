WORKING leftovers (font size 24, first-space text, sidebarPosition), then the phone hunt
2026-12-24T21:16Z

| fault | cause | fix commit | failing test | seen in app | state |
|---|---|---|---|---|---|
| 1 review comment anchors | thread held only line numbers | 79aafe827 (approved design) | review/placement/threads_test.go | not yet in the app | fixed; ee799cfca carried half of it and did not compile, clean clone passes now |
| 2 phone settings | settings for a sidebar, tab strip and browser pane the phone lacks | ee799cfca | appearance-settings, settings-dialog, mobile-shell tests | 390x844 (dialog and list) | fixed; Keybindings left shown |
| 3 chat list in browser | list existed only as the native phone page | ad2ca9acd, 4f274b149 | mobile-shell.test.tsx | to re-check | fixed |
| 4 no-Space splash | browser was sent to the pairing screen, whose controls are native only | ef7be19bf | shell-landing.test.tsx | yes, 390x844 | fixed |
| 5 UI font size | setting reached only the ui-text utilities | 2f12560b6 | theme-tokens.test.ts (token only) | computed sizes in vite | fixed, final checks pending; composer text, attachments, breadcrumb, markdown editor left to WB |
| 6 hunt | - | - | - | - | in progress |
