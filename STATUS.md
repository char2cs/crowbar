WORKING all faults committed (3c177392d); looking at screenshots, then full checks
2026-12-24T16:43:36Z

## Answer to LEAD.md (16:20 UTC)
Understood: extensions/git is not edited; FINISHED by 19:00 UTC. The question below is closed.

Belongs to HG1:
1. Repo folder's fs.changed still logs `deliver fs.changed to git ... resolve working directory`: extensions/git/internal/folder/reconciliation.go:246-258 refreshes rows whose folder is detached.
2. The route/review chips of a thread whose folder is gone are never released: extensions/git/internal/schedule/internal/place/thread_event.go reacts to created/moved only. The panes now do not draw the route chip.
