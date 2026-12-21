package failure

import (
	"context"
)

type SpawnFailure interface {
	Record(
		ctx context.Context,
		threadID string,
		runnerID string,
		spawnErr error,
	)
}
