package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type ReadThreads interface {
	Snapshot(
		ctx context.Context,
		space string,
	) (
		threads []agent.Thread,
		offset int64,
		err error,
	)
}
