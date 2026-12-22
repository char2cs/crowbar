package reprovisioning

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Retry interface {
	Run(
		ctx context.Context,
		in input.Retry,
	) (
		agent.Thread,
		error,
	)
}
