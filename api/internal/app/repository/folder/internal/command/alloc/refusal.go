package alloc

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrHintInvalid        = problem.New(problem.InvalidArgument, "the allocation hint must be a relative name inside the extension directory")
	ErrAllocationScope    = problem.New(problem.InvalidArgument, "an allocation needs a Space, an extension and an absolute path")
	ErrAllocatedElsewhere = problem.New(problem.Conflict, "the path is already allocated to another extension")
)
