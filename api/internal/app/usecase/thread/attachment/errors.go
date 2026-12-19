package attachment

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrFileRequired = problem.New(problem.InvalidArgument, "file name is required")
)
