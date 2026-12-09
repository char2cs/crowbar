package lifecycle

import "context"

type SwitchSpawner interface {
	Spawn(
		ctx context.Context,
		threadID string,
		providerID string,
		in SpawnInput,
	) (
		string,
		error,
	)
}
