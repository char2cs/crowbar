package prompt

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

var (
	ErrNotWaiting    = fmt.Errorf("%w", model.NewProblem(model.ProblemConflict, "this prompt can no longer be answered from Crowbar"))
	ErrNotPending    = fmt.Errorf("%w", model.NewProblem(model.ProblemConflict, "this prompt is no longer pending"))
	ErrNoAnswerPick  = fmt.Errorf("%w", model.NewProblem(model.ProblemInvalidArgument, "an answer must name at least one option"))
	ErrMixedPicks    = fmt.Errorf("%w", model.NewProblem(model.ProblemInvalidArgument, "an answer must pick options of one kind"))
	ErrUnexpressible = fmt.Errorf("%w", model.NewProblem(model.ProblemInvalidArgument, "this provider cannot express that answer"))
	ErrBadPick       = fmt.Errorf("%w", model.NewProblem(model.ProblemInvalidArgument, "the answer does not fit this prompt"))
)
