WORKING next round: EXT-05 proof, TRE-15, CMP-03 stash
2026-12-24T20:29:35Z
Not green: UF-EXT-05 is open (closed keyring), UF-TRE-15 failed once, three greens in a row were not reached. Machine and build are kept.

Full flows-app, 98 cases, nothing else running:
- b8371cf3d, keyring closed: 95/98, only UF-EXT-05
- b2ffaed1ab, keyring closed: 95/98, only UF-EXT-05
- b2ffaed1ab, keyring working: 97/98, only UF-TRE-15 shell/steady
No commit of mine beyond 8d155ce44; the rest of the branch is claude/ext-join up to b2ffaed1ab.
"Closed" = session bus at /run/user/<uid>/bus, keyring with no default collection. Without that bus the test daemon sees no keychain at all, which is not CI conditions.

Proof of the common cause: daemon with the pre-edfaba914 secret probe, closed keyring: 16 of 21 cases fail with every listed symptom, REV-01 step 20 and EXT-08 tab:1 included.

| flow | surface | result | cause | wrong | fix |
|---|---|---|---|---|---|
| UF-ONB-01 | api, shell | pass | secret probe failed extension.list | product | edfaba914 (base) |
| UF-EXT-03, 04, 07 | shell | pass | same, proven | product | edfaba914 (base) |
| UF-SET-03, 06 | shell | pass | same, proven | product | edfaba914 (base) |
| UF-GIT-23 | shell, pane | pass | same, proven | product | edfaba914 (base) |
| UF-WIN-03 | shell | pass | same, proven | product | edfaba914 (base) |
| UF-REV-01 | shell, pane | pass | same, proven | product | edfaba914 (base) |
| UF-EXT-08 | shell | pass | same, proven | product | edfaba914 (base) |
| UF-EXT-05 | shell | pass with working keyring | same, proven | product | edfaba914 (base) |
| UF-EXT-05 | api, cli, shell | OPEN, fails with closed keyring | uninstall purges secrets and the keyring will not open (vault.go) | product | owned by unit E3 (lead) |
| UF-CMP-03 | shell, pane | pass | flow used mod+s to stash, removed on purpose by 671093800 | flow | 8d155ce44 |
| UF-CMP-03 stash restore | - | OPEN | the flow no longer restores a stashed prompt from the + menu; no other flow does (unit tests only) | flow | not done |
| UF-TRE-15 | shell | FAILED once of 3 full runs | not investigated | unknown | open |
