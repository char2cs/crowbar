package refusal

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrCheckoutMissing = problem.New(problem.Conflict, "That branch hasn't been checked out yet — try again once it has")
