QUESTION May HX fix fault 4 (api/internal/adapter/migration is outside its folders; nobody has changed it), or who takes it? HX goes on with everything else.
2026-12-24T16:29:53Z
| # | Sev | What a user sees | Cause | State |
|---|---|---|---|---|
| 1 | S1 | A manifest with a list or mapping as a key beside a merge crashed the parser | gate decoded such keys | fixed 00bd08e4e (30 min fuzz running) |
| 2 | S2 | With a locked system keyring the extension list failed altogether | the keychain probe error failed the list | fixed edfaba914; with a locked keyring removing an extension together with its data still fails (the secret index cannot be read) |
| 3 | S3 | Slow-filesystem cases fail instead of skipping where /dev/fuse may not be opened | only its existence was checked | fixed 1c9eee5f1 |
| 4 | S1 | After upgrading a home made by develop, every conversation is gone (31 of 31 in the reproduction; thread lists empty, also after a restart) | adapter/migration/internal/legacyhome/placementlog/doc.go: the reader Doc has only id, workspaceId, parentId, order, but develop writes schema-2 events that replace /createdAt, /type, /title, so no chat history replays (event.go skips it with a WARN). Likely fix: reader schema 3, upcasters for 1 and 2 keeping only the paths Doc has, and a corpus written in develop's real event shape | open, belongs to the owner of adapter/migration |
