QUESTION fault 1 needs new stored data for review comment anchors: approve the design below?
2026-12-24T20:36Z

| fault | cause | fix commit | failing test | seen in app | state |
|---|---|---|---|---|---|
| 1 review comment anchors | thread record holds only file, side, line numbers | - | - | - | QUESTION |
| 2 phone settings | - | - | - | - | in progress |
| 3 chat list in browser | list existed only as the native phone page | ad2ca9acd | mobile-shell.test.tsx | checking | fixed |
| 4 no-Space splash | browser was sent to the pairing screen, whose controls are native only | ef7be19bf | shell-landing.test.tsx | yes, 390x844 | fixed |
| 5 UI font size | setting reached only the ui-text utilities | 2f12560b6 | theme-tokens.test.ts (token only) | computed sizes in vite | fixed, final checks pending; composer text, attachments, breadcrumb, markdown editor left to WB |
| 6 hunt | - | - | - | - | in progress |

## Fault 1 design

Owner of the anchor: the git extension review service (`extensions/git/internal/review`), record `discussion.Thread`. The UI only renders `lineNumber`. No line content is stored, so a moved line cannot be found again.

Proposal:
- At post time the extension reads the commented side of the file and adds an optional field `anchor` to the thread: the text of lines start..end plus up to 3 lines before and after. Reading it in the extension covers agent posts too.
- At list time the extension looks that text up in the current file and returns the line numbers of the match nearest to the stored ones. Nothing is written back, so there is no second copy of the position.
- No match (line edited or removed): stored numbers are returned as today. Marking such a thread as outdated would be a UI addition and is not included.
- Threads without `anchor` behave as today; no migration.

Question: may the stored thread gain this field?
