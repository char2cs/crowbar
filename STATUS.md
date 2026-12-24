WORKING full flows-app run 1 of 3
2026-12-24T19:43:51Z

First pass on 8d155ce44, keyring that will not open (session bus, no default collection): 23/23 cases of the listed flows passed. Causes of REV-01 and EXT-08 still to be proven (planned: same build with the old vault probe).

| flow | surface | result | cause | wrong | fix |
|---|---|---|---|---|---|
| UF-ONB-01 | api, shell | pass | secret probe failed extension.list; fixed in base by edfaba914 | product (already fixed) | edfaba914 |
| UF-EXT-05 | api, cli, shell | pass | same | product (already fixed) | edfaba914 |
| UF-EXT-03, 04, 07 | shell | pass | expected same, proof pending | | |
| UF-SET-03, 06 | shell | pass | expected same, proof pending | | |
| UF-GIT-23 | shell, api, pane | pass | expected same, proof pending | | |
| UF-WIN-03 | shell, api | pass | expected same, proof pending | | |
| UF-REV-01 | api, shell, pane | pass | proof pending | | |
| UF-EXT-08 | shell, api | pass | proof pending | | |
| UF-CMP-03 | shell, pane | pass | flow pressed mod+s to stash; 671093800 removed that key on purpose. Flow now checks the draft survives mod+s and is sent. The restore-a-stash step is gone (no key makes a stash); + menu restore stays covered by unit tests. Owner: revert 8d155ce44 if mod+s should stash again | flow | 8d155ce44 |
