QUESTION fault 7 only: may HX change api/internal/app/repository/folder and api/internal/internal/migrate so homes already upgraded by the faulty build repair themselves? Restoring the backup already works. Code is final at 76018ab82; last flow run on it is running.
2026-12-24T18:00:06Z
| # | Sev | What a user sees | Cause | State |
|---|---|---|---|---|
| 1 | S1 | A manifest with a list or mapping as a key beside a merge crashed the parser | gate decoded such keys | fixed 00bd08e4e (30 min fuzz running) |
| 2 | S2 | With a locked system keyring the extension list failed altogether | the keychain probe error failed the list | fixed edfaba914; with a locked keyring removing an extension together with its data still fails (the secret index cannot be read) |
| 3 | S3 | Slow-filesystem cases fail instead of skipping where /dev/fuse may not be opened | only its existence was checked | fixed 1c9eee5f1 |
| 4 | S1 | After upgrading a home made by develop every conversation is gone | the reader could not replay develop's schema-2 chat events | fixed 9a0868b76 |
| 5 | S1 | After the upgrade sub-threads and their order are lost | the chat placements in develop's project tree were never read | fixed 9a0868b76 |
| 6 | S2 | After the upgrade a repository's own threads and user folders sit at the space root instead of in the repository | develop records no tree node for them; the upgrade did not imply the parent | fixed 9a0868b76 |
| 7 | S2 | A home already upgraded by the faulty build keeps no threads, and shows folders named with thread ids | that upgrade recorded its steps as done | open. Works today: quit, restore migrate/backups/<run>.tar.gz as its README.txt says, start the fixed build (verified: 31 threads, same places, 209 rows; work done after the faulty upgrade is lost). Automatic repair needs the stray folders removed, which only app/repository/folder can do |
| 8 | S2 | An upgrade from a home older than develop's project tree loses folders and placements | node.db and the folders table were never read | fixed 7326b82cf (unit level; no such home could be made by today's develop daemon) |
| 9 | S3 | Installing a folder as an extension package answers with an internal error | the folder was read as a file | fixed 5c076f187 |
| 10 | S2 | Uninstall in Settings deletes the extension's settings, stored data and secrets on the first click, without asking | the record action has no confirmation | open, belongs to app/desktop/crates/store: add a confirmation to uninstall() in extensions/declaration/settings_lists/header.rs (settingsview already shows RecordAction confirmations) |
| 11 | S2 | After the upgrade, Retry on a failed branch row always fails (403 outside the allowed roots) | app/flow/structure/internal/rule/rule_call.go never sets SpaceRoot | open, belongs to app/flow/structure (MV-1) |
| 12 | S2 | After the upgrade, branches never locked get lock entries (seen through the API, not as badges) | not pinned down; written by the git extension's lock keeper | open, belongs to extensions/git |
| 13 | S2 | With a home the app may not write (~/.crowbar), the app exits without any window | the app gives up opening its log before a window exists | open, belongs to app/desktop/app and crates/diagnostics |
| 14 | S2 | A provider that exits at once leaves the retried prompt shown as sent, with no answer and no message | not pinned down (seen when a session could not be resumed) | open, belongs to engine/agent and the thread view |
| 15 | S3 | One moved or deleted repository makes the git extension log 'activation failed' and a warning every minute | the extension fails on the missing directory | open, belongs to extensions/git |
| 16 | S3 | Some engine messages are chains of internal words (second engine, unwritable home over the command line, bad package) | wrapped errors reach the command line as they are | open |
| 17 | S3 | The thread's folder gone: 'prior prompt delivery outcome is uncertain'; after a crash the same request id is refused with 'no live runner' | reported by the hunting agent | open, belongs to engine/agent |
| 18 | S3 | A second copy of the app on the same home starts its own engine four times and logs errors before giving up | by design of the supervisor (an existing test expects it); the window stays usable | open |
| 21 | S1 | (found in review, never shipped) The upgrade could file a forked worktree inside itself and stop at every start | a worktree filed under its own fork's owner | fixed 76018ab82 |
| 19 | S2 | After the upgrade the thread that owns a worktree can sit outside that worktree's folder, and forked worktrees lose their nesting (found in review) | the tree placement of the owning thread was kept, and every worktree was put directly under its repository | fixed 514aeebb2 |
| 20 | S3 | A thread with no workspace at the top of a project was not imported | its project was forgotten on read | fixed 514aeebb2 |

Fault 4 comparison (home made by a daemon built from origin/develop, upgraded by the fixed build):

| What | develop | upgraded |
|---|---|---|
| projects, order, names | 3 | 3 |
| repository folders | 4 | 4 |
| user folders, nesting | 2 | 2 |
| threads | 31 | 31 |
| message rows, all threads | 209 | 209, identical but for the rewritten attachment path |
| titles, creation times | - | equal |
| sub-thread parents, folder of each thread, relative order | - | equal |
| terminal theme and profiles | - | equal |

Unreadable history: develop keeps such a chat from its read model; the upgrade now does the same and names it in the log.

Kinds of documents the upgrade reads from event stores: chat events (schema 1 and 2), tree events (schema 1: put, given, chat_put, folder_put, taken, chat_dropped), node events (older homes). Workspaces, repositories, projects, chat records, chat ledger, settings and terminal profiles come from develop's read tables. Queued prompts and drafts have no engine-side store.
Design choice for an unreadable chat: keep it from its read record, as develop does; a chat without a record stays listed as skipped-thread:<id> in migrate/ledger.jsonl.
Real-store test tightened in the commit 'HX: the real-store checks no longer accept an upgrade that skips readable chats'.

## What was checked
- In the desktop app (Xvfb, xfwm4, fake providers): first start on a home made by origin/develop; threads, folders, sub-threads; continuing a thread; quit and reopen; kill -9 of the engine with an update waiting; kill -9 of the app; SIGSTOP/SIGCONT for 75 s; two app copies on one home; unwritable home and read-only data folder; a new empty home; Settings, git off and on, review and approve permissions, an update asking for more, uninstall.
- Against the engine (hunting agent): kill -9 at 15 points of the first start; two first starts at once; full disk; read-only folders; going back to develop with the backup; bad, truncated, traversal, wrong-world and wrong-version packages; updates with more and fewer permissions; looping and crashing extensions; kill -9 during install, enable, update, thread creation, a turn, a settings change; port in use; old and new engine on one home.
- Not checked: extension safe mode; going back a version of an extension (no route found); the clock jumping; log growth over a long run; git turned off during a merge; themes, shortcuts, menus, side panels and block renderers from two extensions using each other.

## Checks on 76018ab82
| Check | Result |
|---|---|
| go build + go vet, tags noEmbed / noEmbed,testhooks / noEmbed,roundtrip | pass |
| go test -race -tags noEmbed ./... (whole module, includes tests/flows/lint) | pass |
| golangci-lint --new-from-rev=c5d9c1dc3b | 0 issues |
| deadcode v0.54.0 | clean |
| rabbyte go, comments, folders (changed folders), tree api | 0 findings |
| make wire-check | pass |
| make flows-pr | @FLOWS@ |
| FuzzParse, 30 minutes (on the first fix) | pass, 4.25 million runs |
| Rust and panes checks | not run: no Rust or TypeScript changed |

## Review (a separate agent that did not write the code)
First pass: worktree owners outside their folders and lost fork nesting (fixed 514aeebb2); thread with no workspace skipped (fixed 514aeebb2); unreadable chat losing its place in a pre-tree home (fixed 514aeebb2); a chat whose recorded parent no longer exists goes to the space root (left: not verified that develop can produce it, and the upgrade counts such rows as re-hung). Re-review: one new folder loop (fixed 76018ab82; not reviewed again).

## Still open
Rows 7, 10-18 above. Lead note 1 items are done (rows 1-3).
