package revive

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"
)

type Launcher[D any] struct {
	Live       table.Table[runlive.RunnerExit]
	phases     progress.Phases
	lastActive func(ctx context.Context, threadID string) (string, error)
	carrier    Carrier[D]
}

func NewLauncher[D any](
	live table.Table[runlive.RunnerExit],
	phases progress.Phases,
	lastActive func(ctx context.Context, threadID string) (string, error),
	carrier Carrier[D],
) *Launcher[D] {
	return &Launcher[D]{Live: live, phases: phases, lastActive: lastActive, carrier: carrier}
}

func (r *Launcher[D]) Target(
	ctx context.Context,
	record modelrecord.Record,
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
	providerID, err = r.lastActive(ctx, record.ID)
	if err != nil {
		return "", false, fmt.Errorf("lifecycle: submit prompt: revive: %w", err)
	}
	return providerID, true, nil
}

func (r *Launcher[D]) Launch(
	ctx context.Context,
	hold lease.Hold,
	record modelrecord.Record,
	providerID string,
	request Request,
) (
	submission.Submission,
	error,
) {
	defer r.phases.Enter(ctx, record.ID, r.Live.ReplacementPhase(record.ID))()
	delivery, err := r.carrier.Plan(ctx, record, providerID)
	if err != nil {
		return submission.Submission{}, err
	}
	return r.carrier.Launch(ctx, hold, record, delivery, request)
}
