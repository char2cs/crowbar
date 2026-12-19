package thread

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrAttachmentIDRequired  = problem.New(problem.InvalidArgument, "id required")
	ErrFileFieldRequired     = problem.New(problem.InvalidArgument, "file field required")
	ErrPathAndIDRequired     = problem.New(problem.InvalidArgument, "path and id required")
	ErrAttachmentUnreadable  = problem.New(problem.InvalidArgument, "could not read attachment file")
	ErrAttachmentIsDirectory = problem.New(problem.InvalidArgument, "path is a directory, not a file")
	ErrAttachmentTooLarge    = problem.New(problem.TooLarge, "attachment exceeds the size limit")
	ErrBeginBodyInvalid      = problem.New(problem.InvalidArgument, "id and fileName required")
	ErrCompleteBodyInvalid   = problem.New(problem.InvalidArgument, "fileName required")
	ErrOffsetRequired        = problem.New(problem.InvalidArgument, "offset required")
)
