package lifecycle

import (
	"context"
	"fmt"

	threadhold "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type SwitchLaunch struct {
	providers   SpawnProviders
	descriptors SpawnDescriptors
	store       port.Ledger
	gate        *SwitchGate
	handoff     *SwitchHandoff
	displace    *SwitchDisplace
	spawner     SwitchSpawner
}

func NewSwitchLaunch(
	providers SpawnProviders,
	descriptors SpawnDescriptors,
	store port.Ledger,
	gate *SwitchGate,
	handoff *SwitchHandoff,
	displace *SwitchDisplace,
	spawner SwitchSpawner,
) *SwitchLaunch {
	return &SwitchLaunch{
		providers: providers, descriptors: descriptors, store: store, gate: gate, handoff: handoff,
		displace: displace, spawner: spawner,
	}
}

func (l *SwitchLaunch) SwitchLocked(
	ctx context.Context,
	hold *threadhold.Hold,
	threadID string,
	providerID string,
) (
	runnerID string,
	err error,
) {
	if err = l.providers.RequireEnabled(ctx, providerID); err != nil {
		return "", err
	}
	for {
		var retry bool
		retry, runnerID, err = l.attempt(ctx, hold, threadID, providerID)
		if err != nil || !retry {
			return runnerID, err
		}
	}
}

func (l *SwitchLaunch) attempt(
	ctx context.Context,
	hold *threadhold.Hold,
	threadID string,
	providerID string,
) (
	retry bool,
	runnerID string,
	err error,
) {
	if retry, err = l.gate.Clear(ctx, hold, threadID); retry || err != nil {
		return retry, "", err
	}
	d, err := l.descriptors.Get(ctx, providerID)
	if err != nil {
		return false, "", fmt.Errorf("lifecycle: switch provider: resolve descriptor: %w", err)
	}
	st, err := l.store.State(ctx, threadID)
	if err != nil {
		return false, "", fmt.Errorf("lifecycle: switch provider: plan launch: %w", err)
	}
	launch, err := PlanLaunch(st, d)
	if err != nil {
		return false, "", fmt.Errorf("lifecycle: switch provider: %w", err)
	}
	handover, err := l.handoff.Of(ctx, threadID, providerID, launch.ResumeID)
	if err != nil {
		return false, "", err
	}
	if retry, err = l.displace.Displace(ctx, hold, threadID); retry || err != nil {
		return retry, "", err
	}
	runnerID, err = l.spawner.Spawn(ctx, threadID, providerID, SpawnInput{
		Launch: &launch, Conversation: handover.Conversation, GapTurns: handover.GapTurns, Resuming: handover.Resuming,
	})
	return false, runnerID, err
}
