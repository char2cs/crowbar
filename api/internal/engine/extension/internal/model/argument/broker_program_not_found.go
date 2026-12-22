package argument

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrProgramNotFound = problem.New(problem.NotFound, "program not found")
