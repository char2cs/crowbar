package newthread

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrNotRetryable = problem.New(problem.Conflict, "newthread: only a failed thread setup can be retried")
	ErrNoIntent     = problem.New(problem.Conflict, "newthread: the operation stores no intent to retry")
)
