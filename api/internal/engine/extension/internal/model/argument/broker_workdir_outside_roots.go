package argument

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrWorkdirOutsideRoots = problem.New(problem.Forbidden, "working directory is outside the allowed roots")
