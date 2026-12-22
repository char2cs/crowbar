package retrial

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrNotRetryable = problem.New(problem.Conflict, "newthread: only a failed thread setup can be retried")
