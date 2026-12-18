package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type StopInterruptFunc func(
	ctx context.Context,
	runner session.Runner,
) func(context.Context)

func (f StopInterruptFunc) For(
	ctx context.Context,
	runner session.Runner,
) func(context.Context) {
	return f(ctx, runner)
}
