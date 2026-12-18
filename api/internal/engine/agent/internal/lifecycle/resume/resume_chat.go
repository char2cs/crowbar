package resume

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Chat struct {
	holds    *thread.LiveHolds
	phases   *thread.LivePhases
	Live     *live.RunnerLive
	provider *Provider
	switcher ProviderSwitcher
}

func NewChat(
	holds *thread.LiveHolds,
	phases *thread.LivePhases,
	live *live.RunnerLive,
	provider *Provider,
	switcher ProviderSwitcher,
) *Chat {
	return &Chat{holds: holds, phases: phases, Live: live, provider: provider, switcher: switcher}
}

func (r *Chat) Resume(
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
	defer r.phases.Enter(ctx, threadID, thread.PhaseStarting)()
	return r.switcher.SwitchLocked(ctx, hold, threadID, providerID)
}

func (r *Chat) settledRunner(
	park context.Context,
	hold *thread.LiveHold,
	threadID string,
) (
	runnerID string,
	settled bool,
	err error,
) {
	for {
		view, ok := r.Live.View(threadID)
		if !ok || !view.Exiting {
			return view.Runner.ID, ok, nil
		}
		err = hold.Outside(park, func() error {
			_, _, awaitErr := r.Live.AwaitDormant(park, threadID)
			return awaitErr
		})
		if err != nil {
			return "", false, err
		}
	}
}
