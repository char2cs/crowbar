package wit

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/wallclock"
	"github.com/partite-ai/wacogo/host"
)

func (bindings *Bindings) Caller(
	ctx context.Context,
	clock wallclock.Host,
) (
	caller *host.ComponentInstance,
	err error,
) {
	return bindings.wallClock.Instantiate(ctx, clock)
}
