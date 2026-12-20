package halt

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/haltdep"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type StopRunner interface {
	Stop(
		ctx context.Context,
		threadID string,
		runner model.Runner,
		interrupts haltdep.StopInterrupts,
	) (
		retiring bool,
		err error,
	)
}

type stopRunner struct {
	store      port.Ledger
	turns      haltdep.StopTurns
	moves      haltdep.StopMoves
	ender      haltdep.StopEnder
	background *presence.Background
}

func NewStopRunner(
	store port.Ledger,
	turns haltdep.StopTurns,
	moves haltdep.StopMoves,
	ender haltdep.StopEnder,
	background *presence.Background,
) StopRunner {
	return &stopRunner{store: store, turns: turns, moves: moves, ender: ender, background: background}
}

func (r *stopRunner) Stop(
	ctx context.Context,
	threadID string,
	runner model.Runner,
	interrupts haltdep.StopInterrupts,
) (
	retiring bool,
	err error,
) {
	interrupt := interrupts.For(ctx, runner)
	kept := ""
	if interrupt != nil {
		kept = runner.ID
	}
	plan := NewStopPlan(r.turns, r.moves, threadID, runner.ID, kept)
	if _, _, err = r.store.Do(ctx, threadID, plan.Decide); err != nil {
		return false, fmt.Errorf("lifecycle: stop thread: %w", err)
	}
	if interrupt != nil && plan.Running() {
		r.background.Run(ctx, interrupt)
		return false, nil
	}
	_, retiring = r.ender.MarkEnding(runner, model.AgentExitStopped)
	return retiring, nil
}
