package spawnport

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
)

var (
	ErrProviderExitedDuringStartup = fmt.Errorf("%w", problem.New(
		problem.FailedDependency,
		"lifecycle: spawn runner: provider process exited during startup",
	))
	ErrSpawnSessionRefused = fmt.Errorf("%w", problem.New(
		problem.SessionLost,
		"lifecycle: spawn runner: the provider refused the session this thread resumes",
	))
	ErrSpawnPromptUndeliverable = fmt.Errorf("%w", problem.New(
		problem.BadGateway,
		"lifecycle: spawn runner: the prompt this spawn carries reached no carrier",
	))
)
