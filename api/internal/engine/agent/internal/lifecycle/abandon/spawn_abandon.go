package abandon

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnsite"
)

type SpawnAbandon interface {
	Abandon(
		ctx context.Context,
		runnerID string,
		site spawnsite.SpawnPaths,
	)
}
