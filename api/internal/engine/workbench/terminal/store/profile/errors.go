package profile

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrIDMissing = problem.New(problem.InvalidArgument, "profile id is required")
