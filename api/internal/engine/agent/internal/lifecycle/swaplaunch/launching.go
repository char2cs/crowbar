package swaplaunch

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swaplaunch/handoff"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/step"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type launching struct {
	providers   supplier.Providers
	descriptors supplier.Descriptors
	store       ledgerport.Ledger
	clear       func(ctx context.Context, hold lease.Hold, threadID string) (retry bool, err error)
	handoffOf   func(ctx context.Context, threadID, providerID, sessionID string) (handover handoff.Conversation, err error)
	displace    func(ctx context.Context, hold lease.Hold, threadID string) (retry bool, err error)
	start       func(ctx context.Context, threadID, providerID string, in step.Input) (string, error)
	planLaunch  func(st ledger.State, d *spawn.AliasDescriptor) (delivery.SessionLaunch, error)
}

func NewLaunch(
	deps Deps,
) Launch {
	return &launching{
		providers: deps.Providers, descriptors: deps.Descriptors, store: deps.Store, clear: deps.Clear, handoffOf: deps.HandoffOf,
		displace: deps.Displace, start: deps.Start, planLaunch: deps.PlanLaunch,
	}
}

func (l *launching) SwitchLocked(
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

func (l *launching) attempt(
	ctx context.Context,
	hold lease.Hold,
	threadID string,
	providerID string,
) (
	retry bool,
	runnerID string,
	err error,
) {
	if retry, err = l.clear(ctx, hold, threadID); retry || err != nil {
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
	launchValue, err := l.planLaunch(st, d)
	if err != nil {
		return false, "", fmt.Errorf("lifecycle: switch provider: %w", err)
	}
	handover, err := l.handoffOf(ctx, threadID, providerID, launchValue.ResumeID)
	if err != nil {
		return false, "", err
	}
	if retry, err = l.displace(ctx, hold, threadID); retry || err != nil {
		return retry, "", err
	}
	runnerID, err = l.start(ctx, threadID, providerID, step.Input{
		Launch: &launchValue, Conversation: handover.Conversation, GapTurns: handover.GapTurns, Resuming: handover.Resuming,
	})
	return false, runnerID, err
}
