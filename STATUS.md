QUESTION May I edit extensions/git/ui/src/removerepo so the Delete Repo dialog says how many threads go (fault 1)? Everything else goes on.
2026-12-24T16:58:55Z

| # | Severity | What a user sees | Cause | State |
|---|---|---|---|---|
| 1 | S1 | Delete Repo with a changed locked worktree half-deletes the repo | risk dialog and removal disagree about locked branches | fixed b1fc2c292 (thread count in dialog: needs extensions/git/ui, see question) |
| 2 | S1 | a branch differing only in case is accepted, commits land on the other | name check was case-sensitive | fixed a813c3a27 |
| 3 | S1 | merge into the detached repo row commits on no branch | no check that the parent is on a branch | fixed fbcecc89f |
| 4 | S3 | locked row shows the branch name twice | subtitle repeated the title | fixed 725e6057d |
| 5 | S3 | internal error chains shown to the user | errors reached the screen unmapped | fixed bbed33060 |
| 6 | S2 | git off and on loses thread notices | only the engine held them, and it drops them on disable | fixed e259ff102 (branch-out notices) |
| 7 | S3 | a gone worktree folder writes errors | git still ran in the removed folder | fixed 86e00c1da, 08fae8992 (engine log half belongs to the engine) |
| 8 | S3 | ERROR lines after a worktree is removed outside the app (lead note) | rows refreshed by running git in a gone folder | fixed 86e00c1da |
| 9 | S3 | header branch chip stays after Detach (lead note) | chip kept for rows whose folder is gone; a detached checkout already redraws it | fixed (gone folder), checked in the app |
| 10 | S2 | after a failed new branch, its row cannot be discarded and Delete Repo says it could not read the work at risk | the engine refuses, not "missing", a file check in a folder never created (engine, broker/internal/fs) | fixed 892e6ed8d |
