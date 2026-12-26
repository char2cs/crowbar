package argument

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrInvalidDepth = problem.New(problem.InvalidArgument, "unknown removal depth")
