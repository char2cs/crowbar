package threadargument

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrThreadRequired  = problem.New(problem.InvalidArgument, "thread id is required")
	ErrSpaceRequired   = problem.New(problem.InvalidArgument, "space id is required")
	ErrIDInvalid       = problem.New(problem.InvalidArgument, "thread id is not a UUID")
	ErrPromptIDInvalid = problem.New(problem.InvalidArgument, "prompt id is not a UUID")
	ErrUnknownSurface  = problem.New(problem.InvalidArgument, "unknown surface")
	ErrUploadRequired  = problem.New(problem.InvalidArgument, "upload id and file name are required")
)
