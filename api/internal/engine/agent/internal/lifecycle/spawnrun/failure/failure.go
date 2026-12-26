package failure

import (
	"context"
)

type Failure interface {
	Record(
		ctx context.Context,
		threadID string,
		runnerID string,
		spawnErr error,
	)
}
