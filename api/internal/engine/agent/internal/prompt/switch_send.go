package prompt

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func (p *Prompt) SendWithSwitch(
	ctx context.Context,
	threadID string,
	text string,
	clientRequestID string,
	provider string,
	selection *domain.ChatSelection,
) (
	domain.AgentPromptSubmission,
	error,
) {
	hold, park, err := p.deps.Holds.Acquire(ctx, threadID)
	if err != nil {
		return domain.AgentPromptSubmission{}, fmt.Errorf("prompt: send: %w", err)
	}
	defer hold.Release()
	held := Held{Hold: hold, Park: park}
	if err := p.validateStaged(ctx, threadID, provider, selection); err != nil {
		return domain.AgentPromptSubmission{}, err
	}
	admit := func(
		record thread.Record,
		requestID string,
	) (
		domain.AgentPromptSubmission,
		bool,
		error,
	) {
		providerID, launches, err := p.deliveryLaunch(record, provider)
		if err != nil {
			return domain.AgentPromptSubmission{}, true, err
		}
		if !launches {
			return domain.AgentPromptSubmission{}, false, p.commitStaged(ctx, threadID, selection)
		}
		submission, err := p.launchForDelivery(ctx, held, request{record: record, id: requestID, text: text}, providerID, selection)
		return submission, true, err
	}
	return p.sendHeld(ctx, held, threadID, text, clientRequestID, admit)
}
