package prompt

import (
	"context"
	"fmt"

	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

func (p *Prompt) deliveryLaunch(
	record threadrecord.Record,
	staged string,
) (
	providerID string,
	launches bool,
	err error,
) {
	live, isLive := p.deps.Runners.ByThread(record.ID)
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
	if record.ProviderID == "" {
		return "", false, fmt.Errorf("prompt: send: revive: %w", ErrProviderUnknown)
	}
	return record.ProviderID, true, nil
}

func (p *Prompt) launchForDelivery(
	ctx context.Context,
	held *hold.Hold,
	sending request,
	providerID string,
	selection *modelselection.Chat,
) (
	submission.Submission,
	error,
) {
	threadID := sending.record.ID
	defer p.deps.Phases.Enter(ctx, threadID, p.deps.Replacements.ReplacementPhase(threadID))()
	planned, err := p.planCarrying(ctx, threadID, providerID)
	if err != nil {
		return submission.Submission{}, err
	}
	planned.selection = selection
	return p.launchCarrying(ctx, held, sending, planned)
}

func (p *Prompt) planCarrying(
	ctx context.Context,
	threadID string,
	providerID string,
) (
	Delivery,
	error,
) {
	if err := p.deps.Providers.RequireEnabled(ctx, providerID); err != nil {
		return Delivery{}, err
	}
	if err := p.requireNotBusy(ctx, threadID); err != nil {
		return Delivery{}, err
	}
	target, err := p.deps.Agents.Resolve(ctx, threadID, providerID)
	if err != nil {
		return Delivery{}, fmt.Errorf("prompt: send: resolve descriptor: %w", err)
	}
	live, _ := p.deps.Runners.ByThread(threadID)
	return p.resolveDelivery(ctx, threadID, providerID, live, target.Descriptor)
}
