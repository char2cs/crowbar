package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/interrupt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type promptInterrupts struct {
	interrupter *interrupt.StopInterrupter
}

func (p promptInterrupts) Interrupt(
	ctx context.Context,
	runner model.Runner,
) bool {
	interrupt := p.interrupter.For(ctx, runner)
	if interrupt == nil {
		return false
	}
	interrupt(ctx)
	return true
}
