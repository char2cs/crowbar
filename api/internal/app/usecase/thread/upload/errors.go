package upload

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrOffsetInvalid = problem.New(problem.InvalidArgument, "offset must not be negative")
)
