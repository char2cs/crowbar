package creation

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrRootNotAbsolute = problem.New(problem.InvalidArgument, "space root must be an absolute path")
	ErrFolderNotFound  = problem.New(problem.NotFound, "folder does not exist")
)
