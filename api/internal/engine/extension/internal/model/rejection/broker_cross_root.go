package rejection

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrCrossRoot = problem.New(problem.InvalidArgument, "paths are in different roots")
