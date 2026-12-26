package resume

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"
)

type chatting struct {
	holds          lease.Holds
	phases         progress.Phases
	live           table.Table[runnerexit.Exit]
	provider       Provider
	switchProvider func(ctx context.Context, hold lease.Hold, threadID, providerID string) (string, error)
	records        Records
}

func NewChat(
	holds lease.Holds,
	phases progress.Phases,
	live table.Table[runnerexit.Exit],
	provider Provider,
	switchProvider func(ctx context.Context, hold lease.Hold, threadID, providerID string) (string, error),
	records Records,
) Chat {
	return &chatting{holds: holds, phases: phases, live: live, provider: provider, switchProvider: switchProvider, records: records}
}

func (r *chatting) Resume(
	ctx context.Context,
	threadID string,
) (
	runnerID string,
	err error,
) {
	hold, park, err := r.holds.Acquire(ctx, threadID)
	if err != nil {
		return "", fmt.Errorf("lifecycle: resume thread: %w", err)
	}
	defer hold.Release()
	if err := r.requireNotFailed(ctx, threadID); err != nil {
		return "", fmt.Errorf("lifecycle: resume thread: %w", err)
	}
	runnerID, settled, err := r.settledRunner(park, hold, threadID)
	if err != nil {
		return "", fmt.Errorf("lifecycle: resume thread: %w", err)
	}
	if settled {
		return runnerID, nil
	}
	providerID, err := r.provider.LastActive(ctx, threadID)
	if err != nil {
		return "", fmt.Errorf("lifecycle: resume thread: %w", err)
	}
	defer r.phases.Enter(ctx, threadID, model.PhaseStarting)()
	return r.switchProvider(ctx, hold, threadID, providerID)
}

func (r *chatting) requireNotFailed(
	ctx context.Context,
	threadID string,
) error {
	record, err := r.records.Get(ctx, threadID)
	if err != nil {
		return fmt.Errorf("thread: %w", err)
	}
	return modelrecord.RequireNotFailed(record)
}

func (r *chatting) settledRunner(
	park context.Context,
	hold lease.Hold,
	threadID string,
) (
	runnerID string,
	settled bool,
	err error,
) {
	for {
		view, ok := r.live.View(threadID)
		if !ok || !view.Exiting {
			return view.Runner.ID, ok, nil
		}
		err = hold.Outside(park, func() error {
			_, _, awaitErr := r.live.AwaitDormant(park, threadID)
			return awaitErr
		})
		if err != nil {
			return "", false, err
		}
	}
}
