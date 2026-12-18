package resume

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Chat interface {
	Resume(
		ctx context.Context,
		threadID string,
	) (
		runnerID string,
		err error,
	)
}

type chat struct {
	holds    *thread.LiveHolds
	phases   *thread.LivePhases
	live     *live.RunnerLive
	provider Provider
	switcher ProviderSwitcher
}

func NewChat(
	holds *thread.LiveHolds,
	phases *thread.LivePhases,
	live *live.RunnerLive,
	provider Provider,
	switcher ProviderSwitcher,
) Chat {
	return &chat{holds: holds, phases: phases, live: live, provider: provider, switcher: switcher}
}

func (r *chat) Resume(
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

func (r *chat) settledRunner(
	park context.Context,
	hold *thread.LiveHold,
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
