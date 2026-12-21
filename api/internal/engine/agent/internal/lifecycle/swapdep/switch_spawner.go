package swapdep

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnstep"
)

type SwitchSpawner interface {
	Spawn(
		ctx context.Context,
		threadID string,
		providerID string,
		in spawnstep.SpawnInput,
	) (
		string,
		error,
	)
}
