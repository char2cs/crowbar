package halt

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrShellRequired = problem.New(problem.InvalidArgument, "shell id is required")
)
