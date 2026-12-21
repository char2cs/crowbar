package wit

import (
	"context"

	"github.com/partite-ai/wacogo/host"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/wallclock"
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
