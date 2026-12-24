FINISHED 909061b9a
updated 2026-12-24T19:08Z

Area: changes, review, commit, stash, merge, push (git extension pages). Branch claude/ext-hg2, includes the merge of claude/ext-fx1.

| # | Sev | What a user sees | Cause | State |
|---|-----|------------------|-------|-------|
| 1 | S2 | Review cannot show a new untracked file | new text, emoji/quote names and nested folders all load on this base; the failure seen was the large-file crash (5) | covered by 5 |
| 2 | S3 | Changes panel lists an untracked directory as one file | base already lists its files (diff/tree/new_folder.go); only a folder over 1000 files stays one row | not reproduced |
| 3 | S1 | Parent detached: merge offered with no parent name; it succeeded into a detached HEAD no branch holds | merge did not require a parent branch | fixed, engine refuses and card says so |
| 4a | S3 | Review: "More unchanged context may be available" on a file shown whole | patch did not say it held the whole file | fixed f411954f7, seen in app |
| 4b | S3 | Review: file header counts read "-5 +3", top reads "+3 -5" | header order of the diff library | fixed, seen in app |
| 4c | S3 | Review: hidden-lines row cut off mid-word at narrow widths | library wrapper could not shrink below its text | fixed, seen in app |
| 5 | S1 | Large new file in Review stops the git extension ("out of CPU time"); Review and Changes go blank | patch cut split every line (slow under TinyGo) and the page asked for no limit | fixed b77534193 and earlier, seen in app |
| 6 | S3 | Review header shows escaped names (with space \\303\\251 \\"q\\" ...) | diff library reads git's quoted patch header | fixed b77534193 |
| 7 | S2 | Review shows a renamed file as entirely new | patch read ignored the old path | fixed, seen in app |
| 8 | S1 | Unticked files that were already staged get committed | staged paths never passed to the commit | fixed 3ea68d78a, seen in app |
| 9 | S1 | Commit fails for ever when a deletion is already staged | git add of a path gone from index and worktree | fixed 3ea68d78a, seen in app |
| 10 | S1 | A failed commit throws away the message and re-ticks excluded files | draft cleared before the job ran | fixed 4d8ddb2a0, seen in app |
| 11 | S2 | Clicking a panel file in a folder or with space/accent does not jump to it | pane params only allow word characters; path now encoded by the page | fixed, seen in app |
| 12 | S2 | Review bodies can go blank after the branch changes while open | not reproduced here; the stale diffs of the previous file list it could push are now dropped | fixed the stale-diff cause, blank not reproduced |
| 13 | S2 | After squash and merge the card still listed the files and offered the same merge | base was merge-base only; now the merged tip and the landed commit are stored per worktree and used while the parent still holds them | fixed 2af779f18, 46a7b8bca, 8cf2485c0, squash seen in app. A second squash over the same lines can still report a conflict (plain git merge --squash, as develop) |
| 14 | S3 | Commit errors show internal paths and are clipped | full wrapped error sent to the page; note did not wrap | fixed cb2f3f1be |
| 15 | S3 | "Conflicts with <parent>" note stays after the conflict is gone, until the next merge | the page remembers the aborted merge and nothing the engine reports says the conflict has gone; clearing it on a change event would be a resync effect. A proper fix is the engine predicting conflicts (change/blocker), a design change | open |
| 16 | S3 | A file mode change is not indicated in Review | diff library shows no mode; same on develop not verified | open |
| 17 | S1 | Comments written on the Review page never reached the agent tools, did not count on the panel and did not block a merge; panel "Viewed" ticks did not show in Review | page and panel keys differed from the folder owner key | fixed 5d2b9d883, flow UF-TOL-06 (0867e3c12) fails before and passes after |
| 18 | S1 | Review: a diff whose selected line leaves it (after a comment or while commenting) shows "Could not load", Retry never ends, page can go blank | the diff library throws when a held line selection does not fit the new diff | fixed, seen in app |
| 19 | S3 | Line comments do not follow their line after lines are inserted; drag over line numbers selects one line; own comments not editable without a gh login | same code as develop | open |
| HG1-22 | S3 | Review header shows an empty target when the parent is detached | empty parent name drawn | fixed |

## Open
- 15: see the table.
- 16: a file mode change is not shown in Review; develop not compared.
- 19: same code as develop.
- A second squash over the same lines can still report a conflict (plain git merge --squash, as develop).
- Partial staging of an unticked file is replaced by HEAD in the index when it is unstaged (develop does the same).
- Review comments stored under the old key exist only in test builds; no migration (lead answer).

## Merge note
Lead note 18:56 followed: no second guard. claude/ext-join (b11b088775) already dropped my refuseParent check. Merging 909061b9a into it conflicts in one hunk, the constant block of integrate/combine/combiner.go: keep the headRevision line, drop detachedRefusal. Tried in a scratch copy with the branch at 909061b9a: go test ./internal/... ./tests/... passes.
The blank-name note in change/blocker/obstacles.go could happen (child with conflicts, or a locked row, under a detached parent); fixed 909061b9a.

## Checked in the running app
Changes tree (modified, deleted, renamed, mode change, symlink, binary, image, CRLF, no final newline, very long line, 30,000-line file, quotes/accents/emoji, nested new folders, submodule, 2,000 files), commit (message, failing hook, missing identity, double click, unticked and staged files, glob-like names), Review (side by side, inline, scrolling, jump from the panel, line and general comments, reply, resolve, search, narrow width, dark, file list changing from a terminal), merge card (merge, squash, rebase, conflict, main moved on, detached parent, double click), panel Viewed ticks showing in Review, a page comment blocking the merge. No stash, push, per-file discard or stage controls exist in these pages.

## Checks on 909061b9a
| check | result |
|---|---|
| make -C extensions/git verify | FAILS at test-lists, same on the base: internal/folder/record is in no test list (not my folder) |
| its other steps run one by one: vet-handwritten, no-reflect-json, test, wasm-test | pass |
| make -C extensions/git build | pass |
| ui typecheck, eslint --max-warnings 0, prettier, knip, test | pass (prettier after removing the built dist/) |
| golangci-lint --new-from-rev= on ./internal ./tests ./report | 0 issues (./... also 0 in a copy without ui/node_modules, run on an earlier commit; with node_modules it reads Go files inside them) |
| rabbyte go, comments, folders on extensions/git | 0 findings |
| make wire-check | pass |
| flows UF-GIT-03,05,10,14,18,20,23, UF-REV-01..06, UF-TOL-03,04,06 | 25 run, 0 failed, 0 skipped (on 8cf2485c0 one run failed once: UF-GIT-03 shell, an event deadline while the TinyGo tests ran alongside; alone it passed, and here all pass) |

## Review
One Sonnet reviewer who wrote none of it. Round 1: 6 findings (commit during a merge could drop merged changes; paths read as patterns; unlisted changes unstaged; unborn repo; partial staging; "Show all" undone by refresh), fixed except unborn repo (commit is only offered on worktree rows) and partial staging. Round 2: no remaining faults. Round 3 (comment key, fork point): 1 finding (undoing a merge in the parent hid the child's work), fixed in 8cf2485c0. Not reviewed: that last fix, the line-selection fix, the review header fix and 909061b9a.

## Not covered
Reopening a resolved thread, viewed marks after a ticked file changes again, the agent committing in its own turn, the pull request link compared with develop, merge-commit and rebase strategies against a real repository after the fork point change.
