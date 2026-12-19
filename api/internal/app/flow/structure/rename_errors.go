package structure

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrRenameNotOffered = problem.New(problem.Conflict, "structure: the owner of this row declares no rename")
