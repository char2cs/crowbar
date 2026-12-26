package retrial

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Retrier interface {
	Run(
		ctx context.Context,
		in input.Retry,
	) (
		thread agent.Thread,
		err error,
	)
}
