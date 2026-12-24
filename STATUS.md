QUESTION fault 7 only: may HX change api/internal/app/repository/folder and api/internal/internal/migrate so homes already upgraded by the faulty build repair themselves? Restoring the backup already brings everything back. HX goes on with the hunt.
2026-12-24T16:44:55Z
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
