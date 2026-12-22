package reconcile

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type LapseThreads interface {
	Get(
		ctx context.Context,
		id string,
	) (
		agent.Thread,
		error,
	)
}
