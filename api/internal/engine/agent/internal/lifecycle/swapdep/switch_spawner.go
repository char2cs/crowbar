package swapdep

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/launch"
)

type SwitchSpawner interface {
	Spawn(
		ctx context.Context,
		threadID string,
		providerID string,
		in launch.SpawnInput,
	) (
		string,
		error,
	)
}
