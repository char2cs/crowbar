WORKING merge of ext-join, then rebase check, abort text, revert of revert, counts. NOT by 21:45: fault 6 (not built, reason below)
2026-12-24T20:54Z

| fault | cause | fix commit | failing test | seen in the app | state |
|---|---|---|---|---|---|
| 1 merge card after revert | landed commit stays an ancestor after a revert | 51d470b6d | status/merged_test.go TestForkPointAfterASquashMerge | yes: squash, git revert, card offers files and merge again | fixed, pushed; 5f81c31e9 keeps a reverted merge offered after later edits of the same lines; ad9e02d4c keeps the content check off folder refresh; a parent rewrite of the merged lines still counts as held |
| 2 stale conflict note | the page kept the outcome of an aborted merge | 6e9c90d5a | change/reader_test.go, status/revision_test.go, merge-card.test.tsx | yes: conflict note appears, goes when the parent is fixed; rebase shows the error | fixed, pushed; plus 7e0f00adf: an attempt that conflicts where git names no standing conflict answers with an error (LEAD answer) |
| 3 stale branch name (.git file) | the file watcher saw only the folder tree; HEAD lives in the linked git dir | 2c02e547f | workbench/file/engine_test.go TestEngine_WatchFolderHearsTheHeadOfAGitDirElsewhere | yes (sidebar subtitle data the app serves; web shell draws no sidebar) | fixed, pushed |
| 4 mode change in Review | outline dropped old/new mode; the diff library parses but never draws them | 1a0554d1c | diff/scan/outline_scan_test.go, file-header-meta.test.tsx, review-placeholder.test.ts | yes: Review headers | fixed, pushed |
| 5 Delete Repo title cut | the name was in the one-line window title | c3c93eac0 | removerepo/remove-repo-modal.test.tsx, remove-repo-copy.test.ts | yes: window wraps the name | fixed, pushed; a503a06ca keeps Delete disabled until the name shows (test in remove-repo-modal.test.tsx, not re-seen in the app) |
| 6 thread slot when folder goes | a detached folder keeps its threads; web and desktop hoist them to Space level with their in-folder order | none | none | n/a | not changed: QUESTION below |

Cost of the conflict check (10,000 files, 50 changed on each side, tmpfs): git merge-tree median 10 ms (max 23 ms) as a host process. It runs once per card read (git.status action) of a branch that has a parent and commits, and once after an aborted merge attempt. Never on a folder refresh.

Seen while verifying, not changed: with the web shell on a separate dev server, the daemon answers 403 to the sandboxed extension frame's asset requests (Origin: null); it was bypassed in the test browser only.

For tonight: a503a06ca is the branch head at the cut (faults 1 to 5). Not yet run on it: make verify, make build, wire-check, rabbyte, flows, fresh review.
Lead points taken: fault 1 counts (find the per-commit-pair place, ask before building), fault 6 (build as described, pushed only when complete), after tonight: merge-tree check under rebase strategy, "Nothing was changed" when the abort failed.

QUESTION (fault 1, counts after a revert): nothing in the status code keeps anything per pair of commits, so I have not built it. Smallest place: next to the merge record, one worktree ref refs/worktree/crowbar/merged/<parent>/checked/<held|dropped> naming the parent tip the answer was computed for (the merged tip is already fixed by the record). A refresh with unchanged tips then costs one rev-parse (about 2 ms), no merge-tree. Build that?

QUESTION (fault 6): stopped, not built. Under "no change of the stored placement", two threads of a gone folder have no position of their own at the upper level: both are drawn at the folder's slot, so a row moved between them cannot be stored, and "moves use the positions the clients draw" cannot hold there. Choose: (a) the threads of one gone folder move as one block (a drop between them lands after the block), or (b) detach stores real positions and remembers the old order (a stored log change). (a) also needs publication of drawn thread orders on detach and reattach; I estimate it close to the 200-line limit. Which?

Fault 6 will not be done by 21:45 and nothing of it is on the branch. Two threads of a gone folder have no stored position at the upper level, so a row dropped between them cannot be kept without changing the stored log, which the 20:16 terms forbid. It also needs drawn orders published on detach and reattach. Either allow "a drop inside the group lands after it" or allow the log change.
