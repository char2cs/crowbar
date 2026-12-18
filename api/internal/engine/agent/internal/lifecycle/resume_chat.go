package lifecycle

import (
	"context"
	"fmt"

	threadhold "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
)

type ResumeChat struct {
	holds    *threadhold.Holds
	phases   *phase.Phases
	live     *RunnerLive
	provider *ResumeProvider
	switcher ResumeProviderSwitcher
}

func NewResumeChat(
	holds *threadhold.Holds,
	phases *phase.Phases,
	live *RunnerLive,
	provider *ResumeProvider,
	switcher ResumeProviderSwitcher,
) *ResumeChat {
	return &ResumeChat{holds: holds, phases: phases, live: live, provider: provider, switcher: switcher}
}

func (r *ResumeChat) Resume(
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
	defer r.phases.Enter(ctx, threadID, phase.PhaseStarting)()
	return r.switcher.SwitchLocked(ctx, hold, threadID, providerID)
}

func (r *ResumeChat) settledRunner(
	park context.Context,
	hold *threadhold.Hold,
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
