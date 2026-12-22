package rejection

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrRootItself = problem.New(problem.InvalidArgument, "the root itself cannot be removed")
