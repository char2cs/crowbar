package newthread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type ReprovisionRetry interface {
	Run(
		ctx context.Context,
		in RetryInput,
	) (
		agent.Thread,
		error,
	)
}
