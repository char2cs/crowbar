package lifecycle

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	threadhold "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

type ReviveLauncher[D any] struct {
	live     *RunnerLive
	phases   *phase.Phases
	provider *ResumeProvider
	carrier  ReviveCarrier[D]
}

func NewReviveLauncher[D any](
	live *RunnerLive,
	phases *phase.Phases,
	provider *ResumeProvider,
	carrier ReviveCarrier[D],
) *ReviveLauncher[D] {
	return &ReviveLauncher[D]{live: live, phases: phases, provider: provider, carrier: carrier}
}

func (r *ReviveLauncher[D]) Target(
	ctx context.Context,
	record threadrecord.Record,
	staged string,
) (
	providerID string,
	launch bool,
	err error,
) {
	live, isLive := r.live.ByThread(record.ID)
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

func (r *ReviveLauncher[D]) Launch(
	ctx context.Context,
	hold *threadhold.Hold,
	record threadrecord.Record,
	providerID string,
	request ReviveRequest,
) (
	submission.Submission,
	error,
) {
	defer r.phases.Enter(ctx, record.ID, r.live.ReplacementPhase(record.ID))()
	delivery, err := r.carrier.Plan(ctx, record, providerID)
	if err != nil {
		return submission.Submission{}, err
	}
	return r.carrier.Launch(ctx, hold, record, delivery, request)
}
