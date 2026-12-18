package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type promptInterrupts struct {
	interrupter *lifecycle.StopInterrupter
}

func (p promptInterrupts) Interrupt(
	ctx context.Context,
	runner session.Runner,
) bool {
	interrupt := p.interrupter.For(ctx, runner)
	if interrupt == nil {
		return false
	}
	interrupt(ctx)
	return true
}
