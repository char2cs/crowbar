package spawnrun

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnstep"
)

type SpawnRunner interface {
	Start(
		ctx context.Context,
		threadID string,
		providerID string,
	) (
		string,
		error,
	)
	Open(
		ctx context.Context,
		threadID string,
		providerID string,
	) (
		string,
		error,
	)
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
