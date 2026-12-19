package reconcile

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrRetryNotFailed = problem.New(problem.Conflict, "only a failed owned folder can be retried")
	ErrRetryThread    = problem.New(problem.Conflict, "the folder's thread retries its own setup")
	ErrRetryRemoval   = problem.New(problem.Conflict, "a failed removal is run again from its own item")
	ErrRetryCancelled = problem.New(problem.Conflict, "a cancelled setup is not retried")
	ErrRetryRunning   = problem.New(problem.Conflict, "an attempt is already running")
)
