package reconcile

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type BootOpThreads interface {
	Get(
		ctx context.Context,
		id string,
	) (
		agent.Thread,
		error,
	)
	Create(
		ctx context.Context,
		spec agent.ThreadSpec,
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
