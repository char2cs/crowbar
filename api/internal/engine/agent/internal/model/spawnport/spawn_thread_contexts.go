package spawnport

import (
	"context"
)

type SpawnThreadContexts interface {
	Context(
		ctx context.Context,
		threadID string,
	) (
		string,
		error,
	)
}
