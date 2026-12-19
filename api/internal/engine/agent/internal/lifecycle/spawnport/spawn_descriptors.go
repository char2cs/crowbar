package spawnport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type SpawnDescriptors interface {
	Get(
		ctx context.Context,
		providerID string,
	) (
		*spawn.AliasDescriptor,
		error,
	)
}
