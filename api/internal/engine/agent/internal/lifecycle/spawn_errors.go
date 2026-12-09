package lifecycle

import "github.com/char2cs/crowbar/api/internal/domain/problem"

var (
	ErrProviderExitedDuringStartup = problem.New(
		problem.FailedDependency,
		"lifecycle: spawn runner: provider process exited during startup",
	)
	ErrSpawnSessionRefused = problem.New(
		problem.SessionLost,
		"lifecycle: spawn runner: the provider refused the session this thread resumes",
	)
	ErrSpawnPromptUndeliverable = problem.New(
		problem.BadGateway,
		"lifecycle: spawn runner: the prompt this spawn carries reached no carrier",
	)
)
