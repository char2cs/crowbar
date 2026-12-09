package prompt

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

var (
	ErrNoPromptWaiting = fmt.Errorf("%w", model.NewProblem(model.ProblemConflict, "the provider is no longer waiting on a prompt"))
	ErrNoSuchAnswer    = problem.New(problem.InvalidArgument, "this prompt has no such answer")
	ErrProviderGone    = fmt.Errorf("%w", model.NewProblem(model.ProblemConflict, "the provider is no longer running"))
)
