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
)

type stopEnding struct {
	parks  exclusion.Parks
	locks  exclusion.Locks
	phases progress.Phases
	live   table.Table[runlive.RunnerExit]
	settle func(ctx context.Context, threadID string) error
	stop   func(ctx context.Context, threadID string, runner model.Runner, interrupts runnerdep.StopInterrupts) (retiring bool, err error)
	retire func(ctx context.Context, runner model.Runner, cause string) (exited <-chan struct{}, err error)
}

func NewStopEnd(
	parks exclusion.Parks,
	locks exclusion.Locks,
	phases progress.Phases,
	live table.Table[runlive.RunnerExit],
	settle func(ctx context.Context, threadID string) error,
	stop func(ctx context.Context, threadID string, runner model.Runner, interrupts runnerdep.StopInterrupts) (retiring bool, err error),
	retire func(ctx context.Context, runner model.Runner, cause string) (exited <-chan struct{}, err error),
) StopEnd {
	return &stopEnding{parks: parks, locks: locks, phases: phases, live: live, settle: settle, stop: stop, retire: retire}
}

func (e *stopEnding) End(
	ctx context.Context,
	threadID string,
	interrupts runnerdep.StopInterrupts,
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

func (e *stopEnding) step(
	ctx context.Context,
	threadID string,
	interrupts runnerdep.StopInterrupts,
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
	if _, err = e.retire(ctx, outcome.Runner, model.AgentExitStopped); err != nil {
		return true, fmt.Errorf("lifecycle: stop thread: %w", err)
	}
	return true, nil
}

func (e *stopEnding) decide(
	ctx context.Context,
	threadID string,
	interrupts runnerdep.StopInterrupts,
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
		return runnerdep.StopOutcome{}, e.settle(ctx, threadID)
	}
	if view.Exiting {
		return runnerdep.StopOutcome{WaitFor: view.Exited}, nil
	}
	retire, err := e.stop(ctx, threadID, view.Runner, interrupts)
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
