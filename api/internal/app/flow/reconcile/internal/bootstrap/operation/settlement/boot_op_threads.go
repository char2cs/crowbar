package settlement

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
}
