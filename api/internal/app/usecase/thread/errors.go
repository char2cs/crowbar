package thread

import "github.com/char2cs/crowbar/api/internal/domain/problem"

var (
	ErrThreadRequired  = problem.New(problem.InvalidArgument, "thread id is required")
	ErrSpaceRequired   = problem.New(problem.InvalidArgument, "space id is required")
	ErrIDInvalid       = problem.New(problem.InvalidArgument, "thread id is not a UUID")
	ErrUnknownSurface  = problem.New(problem.InvalidArgument, "unknown surface")
	ErrChoiceRequired  = problem.New(problem.InvalidArgument, "choice id is required")
	ErrOptionsRequired = problem.New(problem.InvalidArgument, "an answer must name at least one option")
	ErrReasonTooLong   = problem.New(problem.InvalidArgument, "reason is too long")
	ErrContentTooLong  = problem.New(problem.InvalidArgument, "content is too long")
	ErrAnswerRequired  = problem.New(problem.InvalidArgument, "answer id is required")
	ErrShellRequired   = problem.New(problem.InvalidArgument, "shell id is required")
	ErrUploadRequired  = problem.New(problem.InvalidArgument, "upload id and file name are required")
	ErrFileRequired    = problem.New(problem.InvalidArgument, "file name is required")
	ErrOffsetInvalid   = problem.New(problem.InvalidArgument, "offset must not be negative")
)
