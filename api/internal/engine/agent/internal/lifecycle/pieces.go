package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnsite"
)

type pieces struct {
	abandon  func(ctx context.Context, runnerID string, site spawnsite.SpawnPaths)
	divide   func(ctx context.Context, threadID, kind, detail string)
	teardown func(ctx context.Context, threadID, runnerID, terminalSessionID string, cause error) error
}
