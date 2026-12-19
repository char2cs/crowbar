package spawnport

import (
	"context"
)

type SpawnProviders interface {
	RequireEnabled(
		ctx context.Context,
		providerID string,
	) error
	MCPEnabled(
		ctx context.Context,
		providerID string,
	) (
		bool,
		error,
	)
}
