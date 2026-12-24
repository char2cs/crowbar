FINISHED 8908ec3820
2026-12-24T22:02Z

| fault | cause | fix commit | failing test | seen in the app | state |
|---|---|---|---|---|---|
| 1 merge card after revert | landed commit stays an ancestor after a revert | 51d470b6d | status/merged_test.go TestForkPointAfterASquashMerge | yes: squash, git revert, card offers files and merge again | fixed, pushed; 5f81c31e9 keeps a reverted merge offered after later edits of the same lines; ad9e02d4c keeps the content check off folder refresh; a parent rewrite of the merged lines still counts as held |
| 2 stale conflict note | the page kept the outcome of an aborted merge | 6e9c90d5a | change/reader_test.go, status/revision_test.go, merge-card.test.tsx | yes: conflict note appears, goes when the parent is fixed; rebase shows the error | fixed, pushed; plus 7e0f00adf: an attempt that conflicts where git names no standing conflict answers with an error (LEAD answer) |
| 3 stale branch name (.git file) | the file watcher saw only the folder tree; HEAD lives in the linked git dir | 2c02e547f | workbench/file/engine_test.go TestEngine_WatchFolderHearsTheHeadOfAGitDirElsewhere | yes (sidebar subtitle data the app serves; web shell draws no sidebar) | fixed, pushed |
| 4 mode change in Review | outline dropped old/new mode; the diff library parses but never draws them | 1a0554d1c | diff/scan/outline_scan_test.go, file-header-meta.test.tsx, review-placeholder.test.ts | yes: Review headers | fixed, pushed |
| 5 Delete Repo title cut | the name was in the one-line window title | c3c93eac0 | removerepo/remove-repo-modal.test.tsx, remove-repo-copy.test.ts | yes: window wraps the name | fixed, pushed; a503a06ca keeps Delete disabled until the name shows (test in remove-repo-modal.test.tsx, not re-seen in the app) |
| 6 thread slot when folder goes | a detached folder keeps its threads; web and desktop hoist them to Space level with their in-folder order | none | none | n/a | handed to another unit by the lead (21:17) |

Cost of the conflict check (10,000 files, 50 changed on each side, tmpfs): git merge-tree median 10 ms (max 23 ms) as a host process. It runs once per card read (git.status action) of a branch that has a parent and commits, and once after an aborted merge attempt. Never on a folder refresh.

Seen while verifying, not changed: with the web shell on a separate dev server, the daemon answers 403 to the sandboxed extension frame's asset requests (Origin: null); it was bypassed in the test browser only.

Head with all of the lead's items: 8908ec3820 (rebase check leaves out only picked commits, abort text, revert of the revert, empty squash, counts once per pair of tips, refused note does not fail the read).

Does writing the note wake the folder watcher? It can, once: the ref file is under .git/refs, which is not in watch-ignore. The refresh that follows finds the stored answer and writes nothing, so it does not loop. A refused write changes no file. This is from the code and the manifest, not measured in the app.

Known on the base, not mine: golangci-lint reports gosec G304 at extensions/git/tests/mergedisk/exec.go:37.

Final checks on 8908ec3820: make verify, make build, ui typecheck, eslint, prettier, knip, test (843), make wire-check: pass. golangci-lint 2.14.0: one finding, gosec G304 at tests/mergedisk/exec.go:37, a file already on the base. rabbyte comments and go: pass; folders: internal/status holds 7 files (accepted by the lead). Flows UF-GIT and UF-REV on the same commit: 22 of 22 live cases pass (8 IDs are retired in the registry).
The git 2.38/2.39 conflict check (lead 21:41) is with somebody else (lead 21:55); not in this head.

Seen in the app covers faults 1 to 5 as first fixed. The later follow-ups (from a503a06ca on) rest on tests only and were not seen in the app again.
The fresh review ran on the branch as it stood at 20:21 UTC (faults 1 to 5); its two real findings are fixed. Later commits were reviewed by the lead, not by a fresh subagent of this unit.
Open: the git 2.38/2.39 conflict check (with somebody else), fault 6 (handed off).
