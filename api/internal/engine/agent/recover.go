package agent

import (
	"context"
	"errors"
	"fmt"

	duemoves "github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/due"

	"github.com/char2cs/crowbar/api/internal/engine/agent/graph"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/due"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/reconcile"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Recover struct {
	thread    *thread.Thread
	reconcile reconcile.Boot
	moves     due.Watch
	prompt    *prompt.Prompt
	records   *store.Store
	parked    duemoves.ParkedReports
}

func newRecover(
	stage *graph.Built,
	parked duemoves.ParkedReports,
) *Recover {
	return &Recover{
		thread:    stage.Thread,
		reconcile: stage.Moves.Reconcile,
		moves:     stage.Moves.Watch,
		prompt:    stage.Prompt.Prompt,
		records:   stage.Records,
		parked:    parked,
	}
}

func (r *Recover) Run(
	ctx context.Context,
) error {
	return errors.Join(
		r.thread.Recover(ctx),
		r.reconcile.Run(ctx),
		r.moves.Resume(ctx),
		r.prompt.SettleOnBoot(ctx),
		r.clearParked(ctx),
	)
}

func (r *Recover) clearParked(
	ctx context.Context,
) error {
	records, err := r.records.List(ctx)
	if err != nil {
		return fmt.Errorf("agent: recover: list threads: %w", err)
	}
	var failures []error
	for _, record := range records {
		failures = append(failures, r.parked.Restarted(ctx, record.ID))
	}
	return errors.Join(failures...)
}
