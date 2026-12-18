package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnrun"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
)

type promptSpawner struct {
	runner *spawnrun.SpawnRunner
}

func (p promptSpawner) Spawn(
	ctx context.Context,
	threadID string,
	providerID string,
	in prompt.SpawnInput,
) (
	runnerID string,
	err error,
) {
	return p.runner.Spawn(ctx, threadID, providerID, spawnInput(in))
}
