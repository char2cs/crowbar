WORKING round 2: headingMark, then html rewrite; NOTE text-loss fix already pushed as 506b0b8e3 (red then green) before the 20:48 note was read
2026-12-24T20:42:29Z

| fault | severity | cause | fix commit | failing test | state |
|---|---|---|---|---|---|
| 1 reply attachments editable on touch | S2 | reply used composer controls that ignored read-only | a5d545996 | markdown-message | fixed |
| 2 queue edit replaces typed text | S2 | message loaded over the composer | 8f15b62e6 | use-composer-draft | fixed |
| 3 Plate hooks outside provider | S3 | static task list used the editor marker | 72d8f721d | markdown-message-static | fixed (same error reproduced; original sighting not confirmable) |
| 4 half-answered question lost | S3 | picks lived in card state | eb1b689ec | use-choice-card | fixed |
| 5 wrong text after engine restart | S3 | engine records one resolution for three cases | d2ce854ac | ask-labels, resolved-tray | fixed (says Not answered here) |
| 6 RTL names clipped at start | S3 | no text direction | 5876abd97 | sidebar-row, sidebar-file-row | fixed |
| 7 external link failure silent | S3 | second open path only logged | afdff6979 | markdown-preview-view | fixed |
| 8 slash catalog 409 on new thread | S3 | asked before setup finished | d6b4b9a5a | use-slash-catalog | fixed (unit only) |
| 9 breadcrumb hides file name | S3 | one scrolling row | c64f694b9 | path-breadcrumb | fixed (not seen in the app) |
| 10 locked branch editable on web/phone | S2 | only desktop set the reason | 2e475464e | use-read-only-reason, shown-root | fixed |
| 11 footer select keeps old labels | S3 | choices copied into state | d3cbc5a17 | select-chip | fixed |
| 12 duplicate theme colour store | S3 | own observer | e9b6e74bc | use-editor-appearance | fixed |
| 13 attachment size two formats | S3 | two formatters | 78cce38a2 | attach-staged | fixed (kept the file card form) |
| 14 settings dropdowns stay open | S3 | closed options stay hidden in the DOM | - | - | no user fault (icon theme select not checked) |
| 15 blank-chat tooltip says Enter | S3 | default send key | 33ea9e952 | agent-empty-document | fixed |
| 16 footer after worktree removal | S3 | desktop shell keeps draft on a removed folder | - | - | open: app/desktop |
| H1 queued prompt stuck after late busy answer | S2 | busy reply after the turn-end row | f603cbb65, 043eeb4eb | chat-outbox | fixed |
| H2 highlight/sub/sup/kbd text cannot be sent | S2 | no markdown writer without MDX | 566e3aa18 | chat-composer-plugins | fixed |
| R1 locked explorer unlocked when the lock gives no reason (review) | S3 | truthiness test on the reason | 763b44a16 | file-explorer-tree | fixed |
| L1 app names git concepts (lead note) | - | two icon tables, git names | e2953f473 | existing tests | done |
| L2 source-rule findings in today's fixes | - | - | e0c15a40e | - | done |

## Checks on 5d9e0263d (all exit 0)
- tsc, eslint --max-warnings 0, prettier --check, knip
- test:coverage: 1308 files, 10533 tests passed; lines 94.96, branches 87, functions 93.89, statements 93.35
- lint:doctor: no issues
- build and bundle budget: boot 566495 of 570000 bytes gzip
- check-ts-rules, rabbyte comments, folders, nogit (with allowlist) on app/panes/src: clean
- check-standards.sh as a whole was last run before the fixes to its panes findings; its api RepoID findings are not in this unit

## Review (separate Sonnet agent, then a re-review)
- no high or medium findings
- locked root with empty reason: fixed (763b44a16)
- two html marks on one text (highlight+underline, kbd+code) keep only the outer one: open
- a file name wider than the whole breadcrumb clips without an ellipsis: open, not seen in a browser
- re-review: no new faults

## Open
- 16: the desktop shell keeps the draft on a removed folder (app/desktop footer contributors); not changed
- 3: the same error is reproduced and fixed; the original sighting cannot be confirmed
- 5: exact wording needs the engine to record a separate resolution when the runner is gone
- 8: proven by unit test only; file loading may hit the same 409 window
- 9: not seen in the running app
- 14: icon theme select not checked
- answer drafts of questions settled elsewhere stay in local storage
- engine: chat titles start with "# " (seen with the fake provider, not investigated)
- web in a browser with no project shows only the splash (/add-host draws native chrome only); not compared with develop
- not exercised: new-thread git footer, settings and the phone routes (native shells only), file editor and markdown preview, most of tablet size
- a 409 on POST prompts while queueing is the designed answer, same as develop

Machine and build are kept; watching claude/ext-wb-lead for COMMIT.

## round 2

| item | severity | cause | fix commit | failing test | state |
|---|---|---|---|---|---|
| 1 html marks combined | | | | | open |
| 2 long file name ellipsis | | | | | open |
| 3 settled question drafts | | | | | open |
| 4 # chat titles | | | | | open |
| 5 web with no project | | | | | open |
| 6 iPhone rename capitalises | | | | | open |
| 7 faults 8 and 9 in a browser | | | | | open |
| 8 hunt: editor, preview, tablet, phone, settings | | | | | open |
