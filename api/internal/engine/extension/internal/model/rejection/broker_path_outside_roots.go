package rejection

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrPathOutsideRoots = problem.New(problem.Forbidden, "path is outside the allowed roots")
