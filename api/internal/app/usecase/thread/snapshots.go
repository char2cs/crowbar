package thread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Snapshots interface {
	Snapshot(
		ctx context.Context,
		threadID string,
	) (
		agent.ThreadSnapshot,
		error,
	)
}
