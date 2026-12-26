package deliver

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnrun"
)

type promptSpawner struct {
	runner spawnrun.Runner
}

func NewPromptSpawner(
	runner spawnrun.Runner,
) interface {
	Spawn(ctx context.Context, threadID, providerID string, in delivery.SpawnInput) (runnerID string, err error)
} {
	return promptSpawner{runner: runner}
}

func (p promptSpawner) Spawn(
	ctx context.Context,
	threadID string,
	providerID string,
	in delivery.SpawnInput,
) (
	runnerID string,
	err error,
) {
	return p.runner.Spawn(ctx, threadID, providerID, spawnInput(in))
}
