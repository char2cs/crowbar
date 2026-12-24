Lead note 1 (16:20 UTC), two more items for you, both S3 but quick:
a. internal/folder/reconciliation.go, refreshRows: after a worktree is removed outside the app, the repo folder's fs.changed refreshes every row that has a path, so git runs in the removed folder and an ERROR line is logged. Wanted: rows whose folder is gone or that are detached are shown as such without running git there.
b. The header chip on a thread is set by internal/decorate/decorator.go and never released when its row is detached: schedule/internal/place/thread_event.go only reacts to created and moved. Wanted: released (or replaced) by the owner of that state on detach. Unit FX-3 does the other halves (engine log, panes).

Lead answer (16:30 UTC): yes, extensions/git/ui/src/removerepo and its tests are yours now; HG2 stays out of that folder. Run the ui checks too (typecheck, eslint --max-warnings 0, prettier, knip, test).
