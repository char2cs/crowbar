package answer

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrChoiceRequired  = problem.New(problem.InvalidArgument, "choice id is required")
	ErrOptionsRequired = problem.New(problem.InvalidArgument, "an answer must name at least one option")
	ErrReasonTooLong   = problem.New(problem.InvalidArgument, "reason is too long")
	ErrContentTooLong  = problem.New(problem.InvalidArgument, "content is too long")
	ErrAnswerRequired  = problem.New(problem.InvalidArgument, "answer id is required")
)
