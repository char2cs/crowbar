package extension

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrUnknownParent = problem.New(problem.InvalidArgument, "folder repository: the parent key names no folder of the owner")
