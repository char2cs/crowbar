package prompt

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func (p *Prompt) deliveryLaunch(
	record thread.Record,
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
	held *thread.LiveHold,
	sending request,
	providerID string,
	selection *model.ChatSelection,
) (
	model.AgentPromptSubmission,
	error,
) {
	threadID := sending.record.ID
	defer p.deps.Phases.Enter(ctx, threadID, p.deps.Replacements.ReplacementPhase(threadID))()
	planned, err := p.planCarrying(ctx, threadID, providerID)
	if err != nil {
		return model.AgentPromptSubmission{}, err
	}
	planned.selection = selection
	return p.launchCarrying(ctx, held, sending, planned)
}

func (p *Prompt) planCarrying(
	ctx context.Context,
	threadID string,
	providerID string,
) (
	delivery,
	error,
) {
	if err := p.deps.Providers.RequireEnabled(ctx, providerID); err != nil {
		return delivery{}, err
	}
	if err := p.requireNotBusy(ctx, threadID); err != nil {
		return delivery{}, err
	}
	target, err := p.deps.Agents.Resolve(ctx, threadID, providerID)
	if err != nil {
		return delivery{}, fmt.Errorf("prompt: send: resolve descriptor: %w", err)
	}
	live, _ := p.deps.Runners.ByThread(threadID)
	return p.resolveDelivery(ctx, threadID, providerID, live, target.Descriptor)
}
