QUESTION UF-EXT-05 (api, cli) still fails on the current base when the keyring will not open: uninstall -> "purge secrets of workflow: secret: index: failed: the system keyring could not be opened". May Purge treat that like "no keychain" (warn that a secret may remain, finish the uninstall)? It changes the "every call refused" case of TestVaultPurgeReportsARefusingKeychain. Without an answer it stays open.
2026-12-24T19:53:18Z

Proof (session bus at /run/user/<uid>/bus, keyring with no default collection): daemon with the pre-edfaba914 probe: 16 of 21 cases fail with every listed symptom, REV-01 step 20 and EXT-08 tab:1 included. Current base: 20 of 23 pass; the 3 failures are the uninstall step of UF-EXT-05. Note: without that bus the daemon sees no keychain at all, so a run without it (my first full run, 98/98) is not CI conditions.

| flow | surface | result | cause | wrong | fix |
|---|---|---|---|---|---|
| UF-ONB-01 | api, shell | pass | secret probe failed extension.list | product | edfaba914 (base) |
| UF-EXT-03, 04, 07 | shell | pass | same, proven | product | edfaba914 (base) |
| UF-SET-03, 06 | shell | pass | same, proven | product | edfaba914 (base) |
| UF-GIT-23 | shell, pane | pass | same, proven | product | edfaba914 (base) |
| UF-WIN-03 | shell | pass | same, proven | product | edfaba914 (base) |
| UF-REV-01 | shell, pane | pass | same, proven | product | edfaba914 (base) |
| UF-EXT-08 | shell | pass | same, proven | product | edfaba914 (base) |
| UF-EXT-05 | shell | pass | same, proven | product | edfaba914 (base) |
| UF-EXT-05 | api, cli | FAIL | uninstall purge fails on an unopenable keyring (vault.go purge/names) | product (see question) | open |
| UF-CMP-03 | shell, pane | pass | flow used mod+s to stash, removed on purpose by 671093800 | flow | 8d155ce44; stash step being restored |
