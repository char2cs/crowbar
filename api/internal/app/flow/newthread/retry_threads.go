package newthread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type RetryThreads interface {
	Get(
		ctx context.Context,
		id string,
	) (
		agent.Thread,
		error,
	)
	Retry(
		ctx context.Context,
		id string,
	) (
		agent.Thread,
		error,
	)
}
