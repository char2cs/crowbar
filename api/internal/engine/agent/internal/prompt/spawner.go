package prompt

import "context"

type Spawner interface {
	Spawn(
		ctx context.Context,
		threadID string,
		providerID string,
		in SpawnInput,
	) (
		runnerID string,
		err error,
	)
}
