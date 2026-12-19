package control

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/launch"
)

type Spawner interface {
	Spawn(
		ctx context.Context,
		threadID string,
		providerID string,
		in launch.SpawnInput,
	) (
		runnerID string,
		err error,
	)
}
