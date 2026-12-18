package wit

import (
	"context"

	"github.com/partite-ai/wacogo/host"
)

func (bindings *Bindings) Caller(
	ctx context.Context,
	clock WallClock,
) (
	caller *host.ComponentInstance,
	err error,
) {
	return bindings.wallClock.Instantiate(ctx, clock)
}
