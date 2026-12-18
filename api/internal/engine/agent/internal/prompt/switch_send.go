package prompt

import (
	"context"
	"fmt"

	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	modelsubmission "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

func (p *Prompt) SendWithSwitch(
	ctx context.Context,
	threadID string,
	text string,
	clientRequestID string,
	provider string,
	selection *modelselection.Chat,
) (
	modelsubmission.Submission,
	error,
) {
	hold, ctx, err := p.deps.Holds.Acquire(ctx, threadID)
	if err != nil {
		return modelsubmission.Submission{}, fmt.Errorf("prompt: send: %w", err)
	}
	defer hold.Release()
	if err := p.validateStaged(ctx, threadID, provider, selection); err != nil {
		return modelsubmission.Submission{}, err
	}
	admit := func(
		record threadrecord.Record,
		requestID string,
	) (
		modelsubmission.Submission,
		bool,
		error,
	) {
		providerID, launches, err := p.deliveryLaunch(record, provider)
		if err != nil {
			return modelsubmission.Submission{}, true, err
		}
		if !launches {
			return modelsubmission.Submission{}, false, p.commitStaged(ctx, threadID, selection)
		}
		submission, err := p.launchForDelivery(ctx, hold, request{record: record, id: requestID, text: text}, providerID, selection)
		return submission, true, err
	}
	return p.sendHeld(ctx, hold, threadID, text, clientRequestID, admit)
}
