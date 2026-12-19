package refusal

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
)

var (
	ErrNotWaiting    = fmt.Errorf("%w", problem.New(problem.Conflict, "this prompt can no longer be answered from Crowbar"))
	ErrNotPending    = fmt.Errorf("%w", problem.New(problem.Conflict, "this prompt is no longer pending"))
	ErrNoAnswerPick  = fmt.Errorf("%w", problem.New(problem.InvalidArgument, "an answer must name at least one option"))
	ErrMixedPicks    = fmt.Errorf("%w", problem.New(problem.InvalidArgument, "an answer must pick options of one kind"))
	ErrUnexpressible = fmt.Errorf("%w", problem.New(problem.InvalidArgument, "this provider cannot express that answer"))
	ErrBadPick       = fmt.Errorf("%w", problem.New(problem.InvalidArgument, "the answer does not fit this prompt"))
)
