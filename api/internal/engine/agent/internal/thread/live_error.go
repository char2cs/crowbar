package thread

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrStopped       = problem.New(problem.Conflict, "thread: stopped while this request waited")
	ErrNoLiveRunner  = problem.New(problem.NotFound, "thread: no live runner")
	ErrHasLiveRunner = problem.New(problem.Conflict, "thread: already has a live runner")
	ErrBusy          = problem.New(problem.ChatBusy, "thread: a turn or a subagent is in progress")
)
