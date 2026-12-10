package newthread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type CreateThreads interface {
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
	Start(
		ctx context.Context,
		id string,
	) (
		agent.Thread,
		error,
	)
}
