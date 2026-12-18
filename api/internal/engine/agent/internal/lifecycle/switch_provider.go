package lifecycle

import (
	"context"
	"fmt"

	threadhold "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
)

type SwitchProvider struct {
	holds    *threadhold.Holds
	phases   *phase.Phases
	live     *RunnerLive
	surfaces SwitchSurface
	locked   ResumeProviderSwitcher
}

func NewSwitchProvider(
	holds *threadhold.Holds,
	phases *phase.Phases,
	live *RunnerLive,
	surfaces SwitchSurface,
	locked ResumeProviderSwitcher,
) *SwitchProvider {
	return &SwitchProvider{holds: holds, phases: phases, live: live, surfaces: surfaces, locked: locked}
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
	defer s.phases.Enter(ctx, threadID, s.live.ReplacementPhase(threadID))()
	if surface != "" {
		if err = s.surfaces.Move(ctx, threadID, surface); err != nil {
			return "", fmt.Errorf("lifecycle: switch provider: %w", err)
		}
	}
	return s.locked.SwitchLocked(park, hold, threadID, providerID)
}
