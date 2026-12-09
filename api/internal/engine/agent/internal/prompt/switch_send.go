package prompt

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func (p *Prompt) SendWithSwitch(
	ctx context.Context,
	threadID string,
	text string,
	clientRequestID string,
	provider string,
	selection *model.ChatSelection,
) (
	model.AgentPromptSubmission,
	error,
) {
	hold, ctx, err := p.deps.Holds.Acquire(ctx, threadID)
	if err != nil {
		return model.AgentPromptSubmission{}, fmt.Errorf("prompt: send: %w", err)
	}
	defer hold.Release()
	if err := p.validateStaged(ctx, threadID, provider, selection); err != nil {
		return model.AgentPromptSubmission{}, err
	}
	admit := func(
		record thread.Record,
		requestID string,
	) (
		model.AgentPromptSubmission,
		bool,
		error,
	) {
		providerID, launches, err := p.deliveryLaunch(record, provider)
		if err != nil {
			return model.AgentPromptSubmission{}, true, err
		}
		if !launches {
			return model.AgentPromptSubmission{}, false, p.commitStaged(ctx, threadID, selection)
		}
		submission, err := p.launchForDelivery(ctx, hold, request{record: record, id: requestID, text: text}, providerID, selection)
		return submission, true, err
	}
	return p.sendHeld(ctx, hold, threadID, text, clientRequestID, admit)
}
