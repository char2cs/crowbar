package rejection

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrPathNotAbsolute = problem.New(problem.InvalidArgument, "path is not absolute")
