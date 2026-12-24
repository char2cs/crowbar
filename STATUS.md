WORKING fault 4: main fix pushed (9a0868b76); now recovery of homes already upgraded with the fault, test tightening, pre-tree homes
2026-12-24T16:44:55Z
| # | Sev | What a user sees | Cause | State |
|---|---|---|---|---|
| 1 | S1 | A manifest with a list or mapping as a key beside a merge crashed the parser | gate decoded such keys | fixed 00bd08e4e (30 min fuzz running) |
| 2 | S2 | With a locked system keyring the extension list failed altogether | the keychain probe error failed the list | fixed edfaba914; with a locked keyring removing an extension together with its data still fails (the secret index cannot be read) |
| 3 | S3 | Slow-filesystem cases fail instead of skipping where /dev/fuse may not be opened | only its existence was checked | fixed 1c9eee5f1 |
| 4 | S1 | After upgrading a home made by develop every conversation is gone | the reader could not replay develop's schema-2 chat events | fixed 9a0868b76 |
| 5 | S1 | After the upgrade sub-threads and their order are lost | the chat placements in develop's project tree were never read | fixed 9a0868b76 |
| 6 | S2 | After the upgrade a repository's own threads and user folders sit at the space root instead of in the repository | develop records no tree node for them; the upgrade did not imply the parent | fixed 9a0868b76 |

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
