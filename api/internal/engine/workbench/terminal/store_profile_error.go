package terminal

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrProfileIDMissing = problem.New(problem.InvalidArgument, "profile id is required")
