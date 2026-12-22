package provider

import (
	"context"
	"fmt"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"
)

type providerSwitching struct {
	holds        lease.Holds
	phases       progress.Phases
	live         table.Table[runnerexit.Exit]
	moveSurface  func(ctx context.Context, threadID, surface string) error
	switchLocked func(ctx context.Context, hold lease.Hold, threadID, providerID string) (runnerID string, err error)
	readRecord   func(ctx context.Context, threadID string) (modelrecord.Record, error)
}

func NewProvider(
	holds lease.Holds,
	phases progress.Phases,
	live table.Table[runnerexit.Exit],
	moveSurface func(ctx context.Context, threadID, surface string) error,
	switchLocked func(ctx context.Context, hold lease.Hold, threadID, providerID string) (runnerID string, err error),
	readRecord func(ctx context.Context, threadID string) (modelrecord.Record, error),
) Provider {
	return &providerSwitching{
		holds: holds, phases: phases, live: live, moveSurface: moveSurface, switchLocked: switchLocked, readRecord: readRecord,
	}
}

func (s *providerSwitching) Switch(
	ctx context.Context,
	threadID string,
	providerID string,
	surface string,
) (
	runnerID string,
	err error,
) {
	hold, park, err := s.holds.Acquire(ctx, threadID)
	if err != nil {
		return "", fmt.Errorf("lifecycle: switch provider: %w", err)
	}
	defer hold.Release()
	if err = s.requireNotFailed(ctx, threadID); err != nil {
		return "", fmt.Errorf("lifecycle: switch provider: %w", err)
	}
	defer s.phases.Enter(ctx, threadID, s.live.ReplacementPhase(threadID))()
	if surface != "" {
		if err = s.moveSurface(ctx, threadID, surface); err != nil {
			return "", fmt.Errorf("lifecycle: switch provider: %w", err)
		}
	}
	return s.switchLocked(park, hold, threadID, providerID)
}

func (s *providerSwitching) requireNotFailed(
	ctx context.Context,
	threadID string,
) error {
	record, err := s.readRecord(ctx, threadID)
	if err != nil {
		return fmt.Errorf("thread: %w", err)
	}
	return modelrecord.RequireNotFailed(record)
}
