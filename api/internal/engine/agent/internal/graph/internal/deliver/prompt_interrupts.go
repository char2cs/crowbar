package deliver

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/interrupt"
)

type promptInterrupts struct {
	interrupter interrupt.Interrupt
}

func NewPromptInterrupts(
	interrupter interrupt.Interrupt,
) interface {
	Interrupt(ctx context.Context, runner model.Runner) bool
} {
	return promptInterrupts{interrupter: interrupter}
}

func (p promptInterrupts) Interrupt(
	ctx context.Context,
	runner model.Runner,
) bool {
	cancel := p.interrupter.For(ctx, runner)
	if cancel == nil {
		return false
	}
	cancel(ctx)
	return true
}
