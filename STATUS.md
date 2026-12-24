FINISHED bd9e91c3a
2026-12-24T18:59:45Z

| # | Severity | What a user sees | Cause | State |
|---|---|---|---|---|
| 1 | S1 | Delete Repo with a changed locked worktree half-deletes the repo | risk dialog and removal disagreed about locked worktrees | fixed b1fc2c292, thread count dd388f1b3 |
| 2 | S1 | a branch differing only in case is accepted, commits land on the other | name check was case-sensitive | fixed a813c3a27 |
| 3 | S1 | merge into the detached repo row commits on no branch | no check that the parent is on a branch | fixed fbcecc89f |
| 4 | S3 | locked row shows the branch name twice | subtitle repeated the title | fixed 7c9e8cef2 (UF-GIT-24 updated, as the lead answered) |
| 5 | S3 | internal error chains shown to the user | errors reached the screen unmapped | fixed bbed33060 |
| 6 | S2 | git off and on loses thread notices | only the engine held them, and it drops them on disable | fixed e259ff102 (branch-out notices) |
| 7 | S3 | a gone worktree folder writes errors | git still ran in the removed folder | fixed 86e00c1da, 08fae8992 (engine log half belongs to the engine) |
| 8 | S3 | ERROR lines after a worktree is removed outside the app (lead note) | rows refreshed by running git in a gone folder | fixed 86e00c1da |
| 9 | S3 | header branch chip stays after Detach (lead note) | chip kept for rows whose folder is gone; a detached checkout already redraws it | fixed (gone folder), checked in the app |
| 10 | S2 | after a failed new branch, its row cannot be discarded and Delete Repo says it could not read the work at risk | the engine refuses, not "missing", a file check in a folder never created (engine, broker/internal/fs) | fixed 892e6ed8d |
| 11 | S2 | a symlinked Crowbar home or a submodule repo would show rows as gone; merge refused as not on a branch (found in review of this work) | paths compared as text | fixed, see git log |
| 12 | S1 | Retry after a failed removal could remove new work unchecked; leftover files could block removal for good (review) | saved "checked" state outlived the failure | fixed 26cbaae3c |
| 13 | S2 | branch notices redrawn into every open space, never forgotten (review) | notices kept without their space | fixed 355f5b26f |
| 14 | S2 | importing a linked worktree or submodule shows a raw error and leaves the repo half added | .git is a file | fixed, see git log |
| 15 | S2 | new branch in a repo with no commit fails with no reason | untyped error | fixed, see git log |
| 16 | S2 | after Detach the thread still says it failed until Retry | the failed state is the new-thread flow state | open, belongs to api/internal (new-thread flow) |
| 17 | S2 | deleting a failed thread leaves its failed row (its x removes it) | nothing tells the extension a thread was deleted | open, engine new-thread flow |
| 18 | S3 | branch name goes stale after a switch in a linked-worktree or submodule repo until a file changes | git dir outside the watched folder | open, engine watcher |
| 19 | S3 | a branch held outside the Space does not say where | fixed text | fixed 101ef95c0 |
| 20 | S3 | importing a bare repo says not a git repository | no bare check | fixed 101ef95c0 |
| 21 | S3 | Discard dialog title cut off with long names | the name was in the title and the shell cuts titles | fixed 101ef95c0 (name moved to the body) |
| 22 | S3 | review header shows an empty target when the parent is detached | - | belongs to HG2 (extensions/git/ui/src/review) |
| 23 | - | make -C extensions/git verify stops at test-lists: internal/diff/untracked is in no list | base failure | open, extensions/git/Makefile and internal/diff |
| HX12 | S2 | after an upgrade, never-locked branches get lock entries | a lock record is written only by Lock, Unlock, a strategy change or a protected (badged) row; what every unlocked row does get is the move rule in the constraints API, by design | not changed: need the exact call HX saw |
| HX15 | S3 | a moved or deleted repository logs an error and a warning every minute | git was run in the missing folder; and (from fault 1) its worktrees could not be removed any more | fixed b0549ffa9, seen quiet in the app |
| 24 | S3 | a failed merge or commit shows the raw internal chain on its operation | integrate/run passes the whole error | open, extensions/git/internal/integrate (run.go) |

Last commit: bd9e91c3a on claude/ext-hg1 (pushed, base c5d9c1dc3b).

## Checked in the app (Xvfb, xfwm4, fake provider)
Import a Repo (normal, missing path), new branch "Rel" next to "rel", new branch and locked worktree, Delete Repo with a dirty locked worktree (listed, thread count, disk and stores empty after), Detach, chips after terminal switch and detach, worktree removed in a terminal, branch_out notice across git off and on, repository folder moved away (log stays quiet). A second agent hunted imports, discard, detach, terminal changes and restarts.
Some of these were on earlier commits of the branch; the lead-list changes of the last hour (19, 20, 21) were checked by tests only.

## Checks on bd9e91c3a
| check | result |
|---|---|
| make -C extensions/git verify | FAILS at test-lists (internal/diff/untracked in no list; base, not touched) |
| its other steps: go vet, go test -race, wasm-test | pass |
| make -C extensions/git build | pass |
| golangci-lint, api config, all issues | 0 (run with ui/node_modules moved aside) |
| rabbyte go, comments, folders | 0 findings |
| make wire-check | pass |
| api/tests/flows/lint | pass |
| ui: typecheck, eslint, prettier, knip, test (802) | pass |
| flows PR suite, 2 shards | one failure, UF-THR-20 (fake failing provider, no git); passed on rerun alone and in earlier full runs |
| flows app journeys | UF-CMP-03 fails, same on the base commit; UF-VER-01/02 failed for a missing keyring service and pass alone with it installed; the rest pass |

## Review
A separate agent found: rows treated as gone behind a symlinked home or in submodule repos; Retry removing work unchecked; leftover files blocking removal; notices redrawn into every space; empty timeout text. All fixed. Its one re-review found one more data-loss edge (leftover check matching paths as text), fixed in a49cff057. NOT reviewed by it: a49cff057 and everything after (subtitle rule, gone repository folder, 19, 20, 21).

## Worth knowing
- Branch notices are now kept in extension storage, the decoration being drawn from it: the engine drops decorations on disable.
- Worktree paths are matched on their last three elements where git may spell them through a symlink. wire/schedule lookup still matches the whole text (older).
- Fault 4: an existing flow expected the old subtitle; updated as the lead answered.
- Some early app runs started the real claude CLI in an empty sandbox home with no credentials, before the launch script pinned the fake one.
- The periodic status loop hit its 2 h background limit; status was updated by hand after that.
- 22 goes to HG2; 16, 17 to another unit, as the lead said.
