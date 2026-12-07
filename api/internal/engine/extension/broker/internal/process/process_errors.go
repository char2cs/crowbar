package process

import "github.com/char2cs/crowbar/api/internal/domain/problem"

var ErrNotAbsolute = problem.New(problem.InvalidArgument, "working directory is not absolute")

var ErrOutsideRoots = problem.New(problem.Forbidden, "working directory is outside the allowed roots")

var ErrProgramNotFound = problem.New(problem.NotFound, "program not found")
