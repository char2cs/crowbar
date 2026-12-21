package provider

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"
)

type providerSwitching struct {
	holds        lease.Holds
	phases       progress.Phases
	live         table.Table[runlive.RunnerExit]
	moveSurface  func(ctx context.Context, threadID, surface string) error
	switchLocked func(ctx context.Context, hold lease.Hold, threadID, providerID string) (runnerID string, err error)
}

func NewSwitchProvider(
	holds lease.Holds,
	phases progress.Phases,
	live table.Table[runlive.RunnerExit],
	moveSurface func(ctx context.Context, threadID, surface string) error,
	switchLocked func(ctx context.Context, hold lease.Hold, threadID, providerID string) (runnerID string, err error),
) SwitchProvider {
	return &providerSwitching{holds: holds, phases: phases, live: live, moveSurface: moveSurface, switchLocked: switchLocked}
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
	defer s.phases.Enter(ctx, threadID, s.live.ReplacementPhase(threadID))()
	if surface != "" {
		if err = s.moveSurface(ctx, threadID, surface); err != nil {
			return "", fmt.Errorf("lifecycle: switch provider: %w", err)
		}
	}
	return s.switchLocked(park, hold, threadID, providerID)
}
