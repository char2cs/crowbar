package argument

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrInvalidRange = problem.New(problem.InvalidArgument, "offset or length is negative")
