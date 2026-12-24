FINISHED 28a7a5b36
2026-12-24T17:03:06Z

Branch claude/ext-ui2, last commit 28a7a5b36. All 7 faults fixed, none left open. Base 886360d03f.
9 commits: one per fault, then two follow-ups (checker findings; React Doctor and review findings), since history is not rewritten.

FAULTS (cause / fix / test that failed before)
1 Footer "+N" (82dd63844). Cause: a chip-counting hook hid what it judged not to fit, inside a non-wrapping row. Fix: chips are direct items of a wrapping bar; + and send sit at the right of the last line; counting code, chip, popover and their tests deleted. In short panes the taller bar spilled below the card, so the 250px floor moved from the message area to its sheet. Test: "draws every option in the footer itself, however narrow it is".
2 Focus stayed on the chip (1f5b09951, 28a7a5b36). Cause: the select chip refocused its own trigger after a pick, and Dropdown did the same on Escape. Fix: the footer moves focus after React has drawn the choice; Dropdown got an optional onEscape. Tests: "puts the keyboard in the field a choice opens", "opens the list a choice reveals...", "gives the keyboard back to the message...", "treats the option already chosen like a fresh choice", "hands the keyboard on Escape to ...".
3 No glyphs (0aa09732f). Cause: the icon name arrived intact and ChoiceList drew only the label. Fix: draw it; check in the success colour, as develop. Test: "draws the check/lock glyph a choice names".
4 Two eyes (e00eec5e6). They differ: left of search opens a read-only preview in a new tab; right of "Markdown" switches this tab to the rich editor. Fix: the second now uses TextAa; "Find in file" and "Editor preferences" got accessible names. Tooltips were already there and do show in a browser. Tests: "names every icon button", "draws the preview and the rich editor with different glyphs".
5 Silent locked file (07abc37b7). Fix, panes rich Markdown view: typing, deleting, Enter or paste raises a toast with the engine's reason (the shell shows it). Desktop Source view is native Rust: unchanged, as the lead decided. Tab lock mark: the desktop one is Rust, left alone. Test: "says why when a letter/deletion/paste changes nothing".
6 Fonts in open extension pages (01dfd3d2a). Cause: the theme version watched only the root class; fonts are root style variables. Fix: watch style too. Test: "sends the theme again when the root font variables change".
7 Autocapitalise (4967b7c14). Fix: literal text on footer text fields, menu searches (incl. Remote branch), rename, terminal-name prompt, ask-form text fields, address bar, link URL, text and pattern settings, extension settings, host name, language search. Tests: 12 "takes ... literally" tests.

CHECKS on 28a7a5b36, all run
tsc ok. eslint ok (first rerun flagged only the generated coverage/ report; ok once removed). prettier ok. knip clean. test:coverage ok: 10467 tests, lines 94.94, statements 93.31, functions 93.88, branches 86.96. lint:doctor 100/100. Build + bundle budget ok: boot 565646 of 570000 B gzip (little room left). check-ts-rules 0. rabbyte comments 0. rabbyte folders: 1 finding (app/panes/src/lib), also on the base. No edits to app/desktop, app/crates, api, extensions, sdk, lint configs or baselines; no new dependency or suppression.

SCREENSHOTS (Chromium; wide, narrow, phone profile, very short, modal; light and dark)
Before: options behind +1/+2/+3, Branch name and Lock at import hidden; two identical eyes; no glyphs.
After: every option visible and wrapping, nothing covers text, + and send on the last line, long branch names end in an ellipsis. On phone widths + and send often take a line of their own. At 240px the "Automatic name" placeholder is shortened.

REVIEW (one Sonnet subagent, one re-review)
Found: Escape on "Branch" opened the Remote branch list (fixed); Space in a locked editor raised the notice (fixed); no test for the message-box wiring (added); a pick puts the caret at the end of the message (left). Re-review: nothing.

CHOICES I MADE
- Picking "Import branch" opens the Remote branch list if no branch is chosen, else focuses it. Escape focuses it without opening.
- "Message box" means the app's usual focus(), which puts the caret at the end.
- The read-only notice ignores Space (it pages) and shortcuts.
- Left as prose: link display text, settings search, terminal find, emoji fields.
- styles/composer-footer.css is the chat underbar, not this footer: unchanged.

OTHER FAULTS SEEN, not fixed
- Web and phone never make the editor read-only for a locked branch: only the desktop pane sets the reason, so the panes' tab lock mark never shows there.
- A select chip keeps the fixed options it mounted with; a footer update with new labels is not shown until remount.
- At phone width the editor breadcrumb clips the path and hides the file name.
- The iOS native rename prompt still autocapitalises (app/mobile/ios/Sources/Feedback/Dialogs.swift, prompt).
- BufferPaneHost is used by no pane entry.
- use-editor-appearance's root colour store now duplicates useThemeVersion.

NOT RUN
No real desktop app, daemon or git extension (screenshots and browser checks used the panes with stubbed data). No real phone or WebKit, so the on-screen keyboard was not checked. No Go or Rust checks (nothing there changed).
