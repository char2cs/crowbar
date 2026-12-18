package swaplaunch

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swapdep"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type SwitchProvider struct {
	holds    *thread.LiveHolds
	phases   *thread.LivePhases
	Live     *live.RunnerLive
	surfaces swapdep.SwitchSurface
	locked   resume.ProviderSwitcher
}

func NewSwitchProvider(
	holds *thread.LiveHolds,
	phases *thread.LivePhases,
	live *live.RunnerLive,
	surfaces swapdep.SwitchSurface,
	locked resume.ProviderSwitcher,
) *SwitchProvider {
	return &SwitchProvider{holds: holds, phases: phases, Live: live, surfaces: surfaces, locked: locked}
}

func (s *SwitchProvider) Switch(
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
	defer s.phases.Enter(ctx, threadID, s.Live.ReplacementPhase(threadID))()
	if surface != "" {
		if err = s.surfaces.Move(ctx, threadID, surface); err != nil {
			return "", fmt.Errorf("lifecycle: switch provider: %w", err)
		}
	}
	return s.locked.SwitchLocked(park, hold, threadID, providerID)
}
