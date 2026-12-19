package attachment

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrNotFound = problem.New(problem.NotFound, "attachment: not found")

var ErrTooLarge = problem.New(problem.TooLarge, "attachment: too large")
