WORKING hunting (rows, drawer, files); second hunter on chat, settings, reconnect
2026-12-24T16:50:55Z

| # | Sev | What a user sees | Cause | State |
|---|---|---|---|---|
| 1 | S2 | Moving a working thread on the phone shows it at the destination, and it stays there after Cancel move, until the turn ends | row-move showed the move before the server placed it | fixed 961cdec25 |
| 2 | S2 | Renaming a space in the phone drawer does nothing, no error | the drawer page cannot reach the engine and called it itself | fixed 183e32dbc |
| 3 | S2 | Moving a thread from a folder out to the Space root while it needs a move request fails (HTTP 500, "move body is missing a required field") | ledger move row requires a target folder; root has none | belongs to engine (api/internal/domain/ledger) |
| 4 | S2 | A plain browser has no chat list, settings or thread switching; "Choose a chat" does nothing. Same on develop | the web client is the phone shell, whose drawer is native only | open, owner decision (would be a redesign) |
| 5 | S3 | Discarding a worktree with uncommitted work shows an error toast "git.discard failed / work-at-risk …" beside the confirm dialog | the engine records the expected refusal as a failed operation | belongs to engine |
| 6 | S3 | Phone IDE offers "New Browser" on web/phone where no browser can load. Same on develop | features/panes new-tab view | belongs to panes |
| 7 | S2 | Phone app relaunch forgets folded rows, the chosen host and each host's last space | their persistence was deleted with the old web sidebar | fixed 9bce9b990 |
| 8 | S3 | Long right-to-left names in the phone drawer lose their first words instead of their last | row label has no text direction (components/sidebar/row) | belongs to sidebar components |
| 9 | S3 | A new branch thread logs a failed request (409 slash-catalog) | asked before the worktree is ready | belongs to chat/engine |

Phone app emulation: chromium with a fake native bridge. WebKit is not installed here and was not run.
