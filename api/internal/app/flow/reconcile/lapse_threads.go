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
	Fail(
		ctx context.Context,
		id string,
		reason string,
	) (
		agent.Thread,
		error,
	)
}
