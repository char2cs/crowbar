package ceiling

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrFull = problem.New(problem.TooLarge, "full")
