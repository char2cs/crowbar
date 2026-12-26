package folderargument

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrSpaceRequired = problem.New(problem.InvalidArgument, "folder: space is required")
	ErrIDRequired    = problem.New(problem.InvalidArgument, "folder: id is required")
	ErrLabelRequired = problem.New(problem.InvalidArgument, "folder: label is required")
	ErrIndexInvalid  = problem.New(problem.InvalidArgument, "folder: index must not be negative")
)
