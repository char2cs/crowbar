package revive

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Launcher[D any] struct {
	Live     *live.RunnerLive
	phases   *thread.LivePhases
	provider *resume.Provider
	carrier  Carrier[D]
}

func NewLauncher[D any](
	live *live.RunnerLive,
	phases *thread.LivePhases,
	provider *resume.Provider,
	carrier Carrier[D],
) *Launcher[D] {
	return &Launcher[D]{Live: live, phases: phases, provider: provider, carrier: carrier}
}

func (r *Launcher[D]) Target(
	ctx context.Context,
	record thread.Record,
	staged string,
) (
	providerID string,
	launch bool,
	err error,
) {
	live, isLive := r.Live.ByThread(record.ID)
	current := record.ProviderID
	if isLive {
		current = live.ProviderID
	}
	if staged != "" && staged != current {
		return staged, true, nil
	}
	if isLive {
		return "", false, nil
	}
	providerID, err = r.provider.LastActive(ctx, record.ID)
	if err != nil {
		return "", false, fmt.Errorf("lifecycle: submit prompt: revive: %w", err)
	}
	return providerID, true, nil
}

func (r *Launcher[D]) Launch(
	ctx context.Context,
	hold *thread.LiveHold,
	record thread.Record,
	providerID string,
	request Request,
) (
	model.AgentPromptSubmission,
	error,
) {
	defer r.phases.Enter(ctx, record.ID, r.Live.ReplacementPhase(record.ID))()
	delivery, err := r.carrier.Plan(ctx, record, providerID)
	if err != nil {
		return model.AgentPromptSubmission{}, err
	}
	return r.carrier.Launch(ctx, hold, record, delivery, request)
}
