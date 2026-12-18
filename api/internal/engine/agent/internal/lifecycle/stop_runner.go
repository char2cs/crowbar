package lifecycle

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	threadbackground "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/background"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type StopRunner struct {
	store      port.Ledger
	turns      StopTurns
	moves      StopMoves
	ender      StopEnder
	background *threadbackground.Background
}

func NewStopRunner(
	store port.Ledger,
	turns StopTurns,
	moves StopMoves,
	ender StopEnder,
	background *threadbackground.Background,
) *StopRunner {
	return &StopRunner{store: store, turns: turns, moves: moves, ender: ender, background: background}
}

func (r *StopRunner) Stop(
	ctx context.Context,
	threadID string,
	runner session.Runner,
	interrupts StopInterrupts,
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
	_, retiring = r.ender.MarkEnding(runner, exit.Stopped)
	return retiring, nil
}
