package argument

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrWorkdirNotAbsolute = problem.New(problem.InvalidArgument, "working directory is not absolute")
