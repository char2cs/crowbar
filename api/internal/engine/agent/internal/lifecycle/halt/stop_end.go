package halt

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/haltdep"
)

type StopEnd interface {
	End(
		ctx context.Context,
		threadID string,
		interrupts haltdep.StopInterrupts,
	) error
}

type stopEnd struct {
	parks  exclusion.Parks
	locks  exclusion.Locks
	phases progress.Phases
	live   table.Table[runlive.RunnerExit]
	stale  StopStale
	runner StopRunner
	ender  haltdep.StopEnder
}

func NewStopEnd(
	parks exclusion.Parks,
	locks exclusion.Locks,
	phases progress.Phases,
	live table.Table[runlive.RunnerExit],
	stale StopStale,
	runner StopRunner,
	ender haltdep.StopEnder,
) StopEnd {
	return &stopEnd{parks: parks, locks: locks, phases: phases, live: live, stale: stale, runner: runner, ender: ender}
}

func (e *stopEnd) End(
	ctx context.Context,
	threadID string,
	interrupts haltdep.StopInterrupts,
) error {
	defer e.parks.Preempt(threadID)()
	defer e.phases.Enter(ctx, threadID, model.PhaseStopping)()
	for {
		done, err := e.step(ctx, threadID, interrupts)
		if done || err != nil {
			return err
		}
	}
}

func (e *stopEnd) step(
	ctx context.Context,
	threadID string,
	interrupts haltdep.StopInterrupts,
) (
	done bool,
	err error,
) {
	outcome, err := e.decide(ctx, threadID, interrupts)
	if err != nil {
		return true, err
	}
	if outcome.WaitFor != nil {
		return false, waitExited(ctx, outcome.WaitFor)
	}
	if !outcome.Retire {
		return true, nil
	}
	if _, err = e.ender.Retire(ctx, outcome.Runner, model.AgentExitStopped); err != nil {
		return true, fmt.Errorf("lifecycle: stop thread: %w", err)
	}
	return true, nil
}

func (e *stopEnd) decide(
	ctx context.Context,
	threadID string,
	interrupts haltdep.StopInterrupts,
) (
	outcome runnerdep.StopOutcome,
	err error,
) {
	unlock, err := e.locks.Lock(ctx, threadID)
	if err != nil {
		return runnerdep.StopOutcome{}, fmt.Errorf("lifecycle: stop thread: %w", err)
	}
	defer unlock()
	view, ok := e.live.View(threadID)
	if !ok {
		return runnerdep.StopOutcome{}, e.stale.Settle(ctx, threadID)
	}
	if view.Exiting {
		return runnerdep.StopOutcome{WaitFor: view.Exited}, nil
	}
	retire, err := e.runner.Stop(ctx, threadID, view.Runner, interrupts)
	return runnerdep.StopOutcome{Runner: view.Runner, Retire: retire}, err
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
