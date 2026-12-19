package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/launch"
)

type promptSpawner struct {
	runner *lifecycle.SpawnRunner
}

func (p promptSpawner) Spawn(
	ctx context.Context,
	threadID string,
	providerID string,
	in launch.SpawnInput,
) (
	runnerID string,
	err error,
) {
	return p.runner.Spawn(ctx, threadID, providerID, spawnInput(in))
}
