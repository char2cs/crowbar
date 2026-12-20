package termwait

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
)

var (
	ErrNoPromptWaiting = fmt.Errorf("%w", problem.New(problem.Conflict, "the provider is no longer waiting on a prompt"))
	ErrNoSuchAnswer    = fmt.Errorf("%w", problem.New(problem.InvalidArgument, "this prompt has no such answer"))
	ErrProviderGone    = fmt.Errorf("%w", problem.New(problem.Conflict, "the provider is no longer running"))
)
