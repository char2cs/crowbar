package prompt

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

var (
	ErrNotWaiting    = fmt.Errorf("%w", model.NewProblem(model.ProblemConflict, "this prompt can no longer be answered from Crowbar"))
	ErrNotPending    = fmt.Errorf("%w", model.NewProblem(model.ProblemConflict, "this prompt is no longer pending"))
	ErrNoAnswerPick  = problem.New(problem.InvalidArgument, "an answer must name at least one option")
	ErrMixedPicks    = problem.New(problem.InvalidArgument, "an answer must pick options of one kind")
	ErrUnexpressible = problem.New(problem.InvalidArgument, "this provider cannot express that answer")
	ErrBadPick       = problem.New(problem.InvalidArgument, "the answer does not fit this prompt")
)
