WORKING verifying fixes in the app, hunting
updated 2026-12-24T16:36Z
Area: changes, review, commit, stash, merge, push (git extension pages).
| # | Sev | What a user sees | Cause | State |
|---|-----|------------------|-------|-------|
| 1 | S2 | Review cannot show a new untracked file ("Could not load this diff") | to be diagnosed | open |
| 2 | S3 | Changes panel lists an untracked directory as one file | base already lists the files (diff/tree/new_folder.go); only a folder over 1000 files stays one row | checking |
| 3 | S2 | Merge card: "Merge into" with no branch, and "nothing to merge" on a branch that is ahead | to be diagnosed | open |
| 4a | S3 | Review: "More unchanged context may be available" on a file shown whole | patch did not say it held the whole file | fixed f411954f7 (app check pending) |
| 4b | S3 | Review: file header counts read "-5 +3", top reads "+3 -5" | header order of the diff library | fixed (app check pending) |
| 4c | S3 | Review: that row cut off at narrow widths | to be checked in the app | open |
| 5 | S1 | Review "Files changed" with a large new file: the git extension is stopped ("out of CPU time"), Review and Changes go blank, every git action fails for a while | patch cut allocated per line and the page asked for unlimited lines | fixed (app check pending) |
