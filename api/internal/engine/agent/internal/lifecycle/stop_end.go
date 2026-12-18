package lifecycle

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
)

type StopEnd struct {
	parks  *hold.Parks
	locks  *hold.Locks
	phases *phase.Phases
	live   *RunnerLive
	stale  *StopStale
	runner *StopRunner
	ender  StopEnder
}

func NewStopEnd(
	parks *hold.Parks,
	locks *hold.Locks,
	phases *phase.Phases,
	live *RunnerLive,
	stale *StopStale,
	runner *StopRunner,
	ender StopEnder,
) *StopEnd {
	return &StopEnd{parks: parks, locks: locks, phases: phases, live: live, stale: stale, runner: runner, ender: ender}
}

func (e *StopEnd) End(
	ctx context.Context,
	threadID string,
	interrupts StopInterrupts,
) error {
	defer e.parks.Preempt(threadID)()
	defer e.phases.Enter(ctx, threadID, phase.PhaseStopping)()
	for {
		done, err := e.step(ctx, threadID, interrupts)
		if done || err != nil {
			return err
		}
	}
}

func (e *StopEnd) step(
	ctx context.Context,
	threadID string,
	interrupts StopInterrupts,
) (
	done bool,
	err error,
) {
	outcome, err := e.decide(ctx, threadID, interrupts)
	if err != nil {
		return true, err
	}
	if outcome.waitFor != nil {
		return false, waitExited(ctx, outcome.waitFor)
	}
	if !outcome.retire {
		return true, nil
	}
	if _, err = e.ender.Retire(ctx, outcome.runner, exit.Stopped); err != nil {
		return true, fmt.Errorf("lifecycle: stop thread: %w", err)
	}
	return true, nil
}

func (e *StopEnd) decide(
	ctx context.Context,
	threadID string,
	interrupts StopInterrupts,
) (
	outcome stopOutcome,
	err error,
) {
	unlock, err := e.locks.Lock(ctx, threadID)
	if err != nil {
		return stopOutcome{}, fmt.Errorf("lifecycle: stop thread: %w", err)
	}
	defer unlock()
	view, ok := e.live.View(threadID)
	if !ok {
		return stopOutcome{}, e.stale.Settle(ctx, threadID)
	}
	if view.Exiting {
		return stopOutcome{waitFor: view.Exited}, nil
	}
	retire, err := e.runner.Stop(ctx, threadID, view.Runner, interrupts)
	return stopOutcome{runner: view.Runner, retire: retire}, err
}

func waitExited(
	ctx context.Context,
	exited <-chan struct{},
) error {
	select {
	case <-exited:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("lifecycle: stop thread: %w", ctx.Err())
	}
}
