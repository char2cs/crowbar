package structure

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrRetryNotOffered = problem.New(problem.Conflict, "structure: this row has nothing to retry")
