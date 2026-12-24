FINISHED 72e599cd4
2026-12-24T17:35:46Z

| # | Sev | What a user sees | Cause | State |
|---|---|---|---|---|
| 1 | S2 | Moving a working thread on the phone shows it at the destination, and it stays there after Cancel move, until the turn ends | row-move showed the move before the server placed it | fixed 961cdec25 |
| 2 | S2 | Renaming a space in the phone drawer does nothing, no error | the drawer page cannot reach the engine and called it itself | fixed 183e32dbc |
| 3 | S2 | Moving a thread from a folder out to the Space root while it needs a move request fails (HTTP 500, "move body is missing a required field") | ledger move row requires a target folder; root has none | belongs to engine (api/internal/domain/ledger) |
| 4 | S2 | A plain browser has no chat list or thread switching and settings only through extension links; "Choose a chat" does nothing. Same on develop | the web client is the phone shell, whose drawer is native only | open, owner decision (would be a redesign) |
| 5 | S3 | Discarding a worktree with uncommitted work shows an error toast "git.discard failed / work-at-risk …" beside the confirm dialog | the engine records the expected refusal as a failed operation | belongs to engine |
| 6 | S3 | Phone IDE offers "New Browser" on web/phone though the plain web has no browser behind it (page loading not tried). Same on develop | features/panes new-tab view | belongs to panes |
| 7 | S2 | Phone app relaunch forgets folded rows, the chosen host and each host's last space | their persistence was deleted with the old web sidebar | fixed 9bce9b990 |
| 8 | S3 | Long right-to-left names in the phone drawer lose their first words instead of their last | row label has no text direction (components/sidebar/row) | belongs to sidebar components |
| 9 | S3 | A new branch thread logs a failed request (409 slash-catalog) | asked before the worktree is ready | belongs to chat/engine |
| 10 | S2 | Tapping a link in a chat on the phone app does nothing. Same on develop | the panes cannot open it, and the app's navigation guard uses an opener call that does not work on iOS (app/mobile src-tauri/src/app/navigation.rs) | now shows why (fb83fd8ed); opening belongs to app/mobile |
| 11 | S1 | Text typed for a new thread is gone after switching chats or reload. Same on develop | every New thread mints a new draft id | open, owner decision: keep one draft per target? |
| 12 | S2 | Sent attachments in replies show delete and reorder buttons on touch, and delete works. Same code on develop | attachment controls not gated on read-only (features/agent/composer/plate) | belongs to chat |
| 13 | S3 | A half-answered question is lost when switching chats | card state is local (features/agent/composer/choice) | belongs to chat |
| 14 | S3 | After an engine restart during a permission prompt the chat says "answered at the terminal" | ask-labels wording for proceeded | belongs to chat/engine |
| 15 | S3 | Phone and web settings offer Sidebar Position, Tab list and Sidebar follows focus, which change nothing there. Same on develop | the appearance tab is shared and the web sidebar is gone | open, owner decision: hide them? |
| 16 | S3 | Settings dropdowns stay open after picking (headless chromium only, both builds) | not traced | open, needs a device check |
| 17 | S3 | After a reload the phone app shows a new thread, not the chat last open; model button reads "Model" until the next send. First same on develop | launch draft; model name not traced | open |
| 18 | S2 | Removing the open thread from the phone drawer slams the drawer shut (develop keeps it) | the shell closes the list on any change of the shown chat | fixed 0cda0d2ee |
| 19 | S3 | An external link in a markdown file preview that fails to open shows nothing | features/editor/markdown/markdown-preview-view.tsx logs it itself | belongs to editor |

## Checks on 72e599cd4
| Check | Result |
|---|---|
| tsc --noEmit | passed |
| eslint --max-warnings 0 | passed |
| prettier --check | passed |
| knip | passed |
| test:coverage | passed (lines 94.94, branches 86.96) |
| lint:doctor | passed, 100/100 |
| build and bundle budget | passed (boot 565293 B of 570000) |
| check-ts-rules.sh | passed |
| rabbyte comments, folders | passed |

## Checked
Chromium at phone size, tablet and desktop width, plus a phone-app emulation (fake native bridge) for the drawer, files page and settings page; side by side with an origin/develop build where noted.
Drawer rows: new thread, rename, new folder, remove, move and cancel, lock and unlock, detach, discard up to its dialog, import branches, kill agent, new branch from a repo, long and right-to-left names, landscape, engine stop and start, space switch, relaunch, space removed elsewhere. Space rename. Files page. IDE: files, markdown file, terminal. Chat: send, stop, permission, question, queue, drafts, reload, two browsers, connection lost and back. Settings: agents, git extension, themes, font size.

Not checked: WebKit (not installed), a real device, pairing a second device over TLS, on-screen keyboard and safe areas, extension pages inside their frames on the phone app (the emulation cannot load them), hosts settings, very long chat history, browser zoom.

## Review (separate Sonnet reviewer)
First pass: (1) HIGH the link navigation could not open anything on iOS and would have failed silently: reverted, the error is now shown. (2) the drawer fix also swallowed the user's own navigation, (3) it missed removal of a parent thread: both fixed 007207225. Other areas: no fault.
Second pass: no fault in the drawer change; one gap in features/editor (row 19). The later 72e599cd4 (store layout and tests for the TypeScript rules) was not reviewed; all checks ran on it.

## Still open
Owner decisions: rows 4, 11, 15. Needs a device: 16. Other units: 3, 5, 6, 8, 9, 10 (opening), 12, 13, 14, 19. Not traced: 17.
Note: 630d2949e is a plain git revert, so its subject and trailer do not follow the unit's commit format (history not rewritten).
