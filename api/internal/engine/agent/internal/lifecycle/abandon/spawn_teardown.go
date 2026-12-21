package abandon

import (
	"context"
)

type SpawnTeardown interface {
	Teardown(
		ctx context.Context,
		threadID string,
		runnerID string,
		terminalSessionID string,
		cause error,
	) error
}
