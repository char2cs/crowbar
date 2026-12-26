package icon

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrEmptyImage = problem.New(problem.InvalidArgument, "an icon image has no bytes")
