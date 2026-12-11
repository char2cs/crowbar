package newthread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type StartThreads interface {
	Start(
		ctx context.Context,
		id string,
	) (
		agent.Thread,
		error,
	)
}
