WORKING lead items done (1 fuzz running), hunting
2026-12-24T16:29:53Z
| # | Sev | What a user sees | Cause | State |
|---|---|---|---|---|
| 1 | S1 | A manifest with a list or mapping as a key beside a merge crashed the parser | gate decoded such keys | fixed 00bd08e4e (30 min fuzz running) |
| 2 | S2 | With a locked system keyring the extension list failed altogether | the keychain probe error failed the list | fixed edfaba914; with a locked keyring removing an extension together with its data still fails (the secret index cannot be read) |
| 3 | S3 | Slow-filesystem cases fail instead of skipping where /dev/fuse may not be opened | only its existence was checked | fixed 1c9eee5f1 |
