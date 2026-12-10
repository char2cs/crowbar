package agent

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Recover struct {
	thread    *thread.Thread
	reconcile *lifecycle.ReconcileBoot
	prompt    *prompt.Prompt
}

func newRecover(
	stage *stages,
) *Recover {
	return &Recover{
		thread:    stage.thread,
		reconcile: stage.moves.reconcile,
		prompt:    stage.prompt.prompt,
	}
}

func (r *Recover) Run(
	ctx context.Context,
) error {
	return errors.Join(
		r.thread.Recover(ctx),
		r.reconcile.Run(ctx),
		r.prompt.SettleOnBoot(ctx),
	)
}
