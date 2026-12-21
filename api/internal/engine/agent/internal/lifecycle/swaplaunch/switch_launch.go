package swaplaunch

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/prepare"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnstep"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swap"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swapdep"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type SwitchLaunch interface {
	SwitchLocked(
		ctx context.Context,
		hold lease.Hold,
		threadID string,
		providerID string,
	) (
		runnerID string,
		err error,
	)
}

type switchLaunch struct {
	providers   spawnport.SpawnProviders
	descriptors spawnport.SpawnDescriptors
	store       port.Ledger
	gate        swap.SwitchGate
	handoff     SwitchHandoff
	displace    swap.SwitchDisplace
	spawner     swapdep.SwitchSpawner
}

func NewSwitchLaunch(
	providers spawnport.SpawnProviders,
	descriptors spawnport.SpawnDescriptors,
	store port.Ledger,
	gate swap.SwitchGate,
	handoff SwitchHandoff,
	displace swap.SwitchDisplace,
	spawner swapdep.SwitchSpawner,
) SwitchLaunch {
	return &switchLaunch{
		providers: providers, descriptors: descriptors, store: store, gate: gate, handoff: handoff,
		displace: displace, spawner: spawner,
	}
}

func (l *switchLaunch) SwitchLocked(
	ctx context.Context,
	hold lease.Hold,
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

func (l *switchLaunch) attempt(
	ctx context.Context,
	hold lease.Hold,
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
	launchValue, err := prepare.PlanLaunch(st, d)
	if err != nil {
		return false, "", fmt.Errorf("lifecycle: switch provider: %w", err)
	}
	handover, err := l.handoff.Of(ctx, threadID, providerID, launchValue.ResumeID)
	if err != nil {
		return false, "", err
	}
	if retry, err = l.displace.Displace(ctx, hold, threadID); retry || err != nil {
		return retry, "", err
	}
	runnerID, err = l.spawner.Spawn(ctx, threadID, providerID, spawnstep.SpawnInput{
		Launch: &launchValue, Conversation: handover.Conversation, GapTurns: handover.GapTurns, Resuming: handover.Resuming,
	})
	return false, runnerID, err
}
