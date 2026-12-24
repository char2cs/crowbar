WORKING fault 3 (merge card), then 4c; hunter subagent running
updated 2026-12-24T16:48Z
Area: changes, review, commit, stash, merge, push (git extension pages).
| # | Sev | What a user sees | Cause | State |
|---|-----|------------------|-------|-------|
| 1 | S2 | Review cannot show a new untracked file | new text, emoji/quote names and nested folders all load on this base; the failure seen was the large-file crash (5) | covered by 5 |
| 2 | S3 | Changes panel lists an untracked directory as one file | base already lists the files (diff/tree/new_folder.go); only a folder over 1000 files stays one row | checking |
| 3 | S2 | Merge card: "Merge into" with no branch, and "nothing to merge" on a branch that is ahead | to be diagnosed | open |
| 4a | S3 | Review: "More unchanged context may be available" on a file shown whole | patch did not say it held the whole file | fixed f411954f7, seen in app |
| 4b | S3 | Review: file header counts read "-5 +3", top reads "+3 -5" | header order of the diff library | fixed, seen in app |
| 4c | S3 | Review: that row cut off at narrow widths | to be checked in the app | open |
| 5 | S1 | Large new file in Review stops the git extension ("out of CPU time"); Review and Changes go blank | patch cut split every line (slow under TinyGo) and the page asked for no limit | fixed b77534193 and earlier, seen in app |
| 6 | S3 | Review header shows escaped names (with space \\303\\251 \\"q\\" ...) | diff library reads git's quoted patch header | fixed b77534193 |
| 7 | S2 | Review shows a renamed file as entirely new (+30) | patch read ignored the old path | fixed, app check pending |
