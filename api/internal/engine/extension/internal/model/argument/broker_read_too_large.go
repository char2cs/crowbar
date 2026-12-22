package argument

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrReadTooLarge = problem.New(problem.TooLarge, "read length exceeds the limit")
