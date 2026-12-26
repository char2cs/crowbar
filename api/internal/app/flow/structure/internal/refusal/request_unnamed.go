package refusal

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrRequestIDRequired = problem.New(problem.InvalidArgument, "requestId is required")
