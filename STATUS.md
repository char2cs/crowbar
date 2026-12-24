WORKING fault 4
2026-12-24T20:00Z

| fault | cause | fix commit | failing test | seen in the app | state |
|---|---|---|---|---|---|
| 1 merge card after revert | landed commit stays an ancestor after a revert | 51d470b6d | status/merged_test.go TestForkPointAfterASquashMerge | not yet | fixed, pushed; a parent rewrite of the merged lines still counts as held |
| 2 stale conflict note | the page kept the outcome of an aborted merge | 6e9c90d5a | change/reader_test.go, status/revision_test.go, merge-card.test.tsx | not yet | fixed, pushed; limits: needs git 2.38; see QUESTION on rebase |
| 3 stale branch name (.git file) | the file watcher saw only the folder tree; HEAD lives in the linked git dir | 2c02e547f | workbench/file/engine_test.go TestEngine_WatchFolderHearsTheHeadOfAGitDirElsewhere | not yet | fixed, pushed |
| 4 mode change in Review | | | | | todo |
| 5 Delete Repo title cut | | | | | todo |
| 6 thread slot when folder goes | | | | | todo |

QUESTION (fault 2): a rebase can conflict commit by commit where the two tips merge cleanly. The card then says nothing after the aborted rebase. Smallest design if a word is wanted: the merge action answers that one attempt with an error text; the card keeps no conflict state.
