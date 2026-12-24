WORKING faults 1,2,3(engine),6 committed; fault 4 no change (follows rule); next fault 5
2026-12-24T16:29:15Z

## Question (work goes on for the rest)
Fault 3, second log line: needs a change in extensions/git, which this unit may not edit. May it be edited, or is it left to another unit?

Reproduced: removing a worktree logs two `deliver fs.changed to git ... resolve working directory` lines. One is the removed worktree's own signal (fixed in the engine). The other is the REPO folder's signal (folder exists): extensions/git/internal/folder/reconciliation.go:225-231 builds targets = the repo's whole tree and reconciliation.go:246-258 `refreshRows` refreshes every row with a path, detached ones too, so git is run in the removed directory. Skipping detached rows there would end it.

Also (fault 2): the stale header chip is set by extensions/git (decorate/decorator.go:26-35) and never released on detach (schedule/internal/place/thread_event.go:40-66 reacts only to created/moved). The panes fix hides it; releasing it in the extension would be the other half.
