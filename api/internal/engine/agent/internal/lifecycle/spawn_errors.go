package lifecycle

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

var (
	ErrProviderExitedDuringStartup = fmt.Errorf("%w", model.NewProblem(
		model.ProblemFailedDependency,
		"lifecycle: spawn runner: provider process exited during startup",
	))
	ErrSpawnSessionRefused = fmt.Errorf("%w", model.NewProblem(
		model.ProblemSessionLost,
		"lifecycle: spawn runner: the provider refused the session this thread resumes",
	))
	ErrSpawnPromptUndeliverable = fmt.Errorf("%w", model.NewProblem(
		model.ProblemBadGateway,
		"lifecycle: spawn runner: the prompt this spawn carries reached no carrier",
	))
)
