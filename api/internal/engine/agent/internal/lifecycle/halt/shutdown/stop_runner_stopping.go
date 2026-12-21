package shutdown

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"

	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type stopRunnerStopping struct {
	store      port.Ledger
	plan       func(threadID, runnerID, kept string) StopPlanner
	markEnding func(runner model.Runner, cause string) (exited <-chan struct{}, ok bool)
	background presence.Background
}

func NewStopRunner(
	store port.Ledger,
	plan func(threadID, runnerID, kept string) StopPlanner,
	markEnding func(runner model.Runner, cause string) (exited <-chan struct{}, ok bool),
	background presence.Background,
) StopRunner {
	return &stopRunnerStopping{store: store, plan: plan, markEnding: markEnding, background: background}
}

func (r *stopRunnerStopping) Stop(
	ctx context.Context,
	threadID string,
	runner model.Runner,
	interrupts runnerdep.StopInterrupts,
) (
	retiring bool,
	err error,
) {
	interrupt := interrupts(ctx, runner)
	kept := ""
	if interrupt != nil {
		kept = runner.ID
	}
	plan := r.plan(threadID, runner.ID, kept)
	if _, _, err = r.store.Do(ctx, threadID, plan.Decide); err != nil {
		return false, fmt.Errorf("lifecycle: stop thread: %w", err)
	}
	if interrupt != nil && plan.Running() {
		r.background.Run(ctx, interrupt)
		return false, nil
	}
	_, retiring = r.markEnding(runner, model.AgentExitStopped)
	return retiring, nil
}
