QUESTION fault 6: build the engine design in the table (drawn order of a detached folder's threads)? Going on with checks
2026-12-24T20:08Z

| fault | cause | fix commit | failing test | seen in the app | state |
|---|---|---|---|---|---|
| 1 merge card after revert | landed commit stays an ancestor after a revert | 51d470b6d | status/merged_test.go TestForkPointAfterASquashMerge | not yet | fixed, pushed; ad9e02d4c keeps the content check off folder refresh; a parent rewrite of the merged lines still counts as held |
| 2 stale conflict note | the page kept the outcome of an aborted merge | 6e9c90d5a | change/reader_test.go, status/revision_test.go, merge-card.test.tsx | not yet | fixed, pushed; plus 7e0f00adf: an attempt that conflicts where git names no standing conflict answers with an error (LEAD answer) |
| 3 stale branch name (.git file) | the file watcher saw only the folder tree; HEAD lives in the linked git dir | 2c02e547f | workbench/file/engine_test.go TestEngine_WatchFolderHearsTheHeadOfAGitDirElsewhere | not yet | fixed, pushed |
| 4 mode change in Review | outline dropped old/new mode; the diff library parses but never draws them | 1a0554d1c | diff/scan/outline_scan_test.go, file-header-meta.test.tsx, review-placeholder.test.ts | not yet | fixed, pushed |
| 5 Delete Repo title cut | the name was in the one-line window title | c3c93eac0 | removerepo/remove-repo-modal.test.tsx, remove-repo-copy.test.ts | not yet | fixed, pushed |
| 6 thread slot when folder goes | a detached folder keeps its threads; web and desktop hoist them to Space level with their in-folder order | none | none | n/a | not changed: QUESTION below |

Cost of the conflict check (10,000 files, 50 changed on each side, tmpfs): git merge-tree median 10 ms (max 23 ms) as a host process. It runs once per card read (git.status action) of a branch that has a parent and commits, and once after an aborted merge attempt. Never on a folder refresh.

QUESTION (fault 1): the content check (about 12 ms) runs for card and review reads only, not on folder refresh (5 ms budget). After a revert the sidebar line counts therefore stay as for a merged branch while the card offers the merge. Acceptable, or should the refresh pay for it on squash-merged branches?

QUESTION (fault 6): the order belongs to the engine (api/internal/domain/folder/tree). Smallest design: Tree.Children counts a thread of a detached folder as a row of that folder's parent at the folder's order (the thread keeps folderId and its in-folder order for reattach; several threads of one folder sort by that order), thread views report the drawn order, and detach and reattach publish the affected thread placements. Web and desktop sorting stay as they are. It is not small: move positions at that level and publication both change. Build it as described?
