WORKING fault 1 (Delete Repo with a locked worktree)
2026-12-24T16:28:49Z

| # | Severity | What a user sees | Cause | State |
|---|---|---|---|---|
| 1 | S1 | Delete Repo with a changed locked worktree half-deletes the repo | risk dialog and removal disagree about locked branches | open |
| 2 | S1 | a branch differing only in case is accepted, commits land on the other | name check was case-sensitive | fixed a813c3a27 |
| 3 | S1 | merge into the detached repo row commits on no branch | - | open |
| 4 | S3 | locked row shows the branch name twice | - | open |
| 5 | S3 | internal error chains shown to the user | errors reached the screen unmapped | fixed bbed33060 |
| 6 | S2 | git off and on loses thread notices | - | open |
| 7 | S3 | a gone worktree folder writes errors | - | open |
| 8 | S3 | ERROR lines after a worktree is removed outside the app (lead note) | rows refreshed by running git in a gone folder | open |
| 9 | S3 | header branch chip stays after Detach (lead note) | chip never released on detach | open |
