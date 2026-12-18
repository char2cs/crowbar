package rejection

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrInvalidDepth = problem.New(problem.InvalidArgument, "unknown removal depth")

var ErrInvalidRange = problem.New(problem.InvalidArgument, "offset or length is negative")

var ErrReadTooLarge = problem.New(problem.TooLarge, "read length exceeds the limit")
