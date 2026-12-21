package swaplaunch

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swapdep"
)

type SwitchProvider interface {
	Switch(
		ctx context.Context,
		threadID string,
		providerID string,
		surface string,
	) (
		runnerID string,
		err error,
	)
}

type switchProvider struct {
	holds    lease.Holds
	phases   progress.Phases
	live     table.Table[runlive.RunnerExit]
	surfaces swapdep.SwitchSurface
	locked   resume.ProviderSwitcher
}

func NewSwitchProvider(
	holds lease.Holds,
	phases progress.Phases,
	live table.Table[runlive.RunnerExit],
	surfaces swapdep.SwitchSurface,
	locked resume.ProviderSwitcher,
) SwitchProvider {
	return &switchProvider{holds: holds, phases: phases, live: live, surfaces: surfaces, locked: locked}
}

func (s *switchProvider) Switch(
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
		if err = s.surfaces.Move(ctx, threadID, surface); err != nil {
			return "", fmt.Errorf("lifecycle: switch provider: %w", err)
		}
	}
	return s.locked.SwitchLocked(park, hold, threadID, providerID)
}
