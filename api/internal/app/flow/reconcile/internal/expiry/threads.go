package expiry

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Threads interface {
	Get(
		ctx context.Context,
		id string,
	) (
		agent.Thread,
		error,
	)
}
