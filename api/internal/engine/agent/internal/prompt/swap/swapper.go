package swap

import (
	"context"
	"fmt"

	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	modelsubmission "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

type Swapper struct {
	deps Deps
}

func New(
	deps Deps,
) *Swapper {
	return &Swapper{deps: deps}
}

func (s *Swapper) Send(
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
	hold, ctx, err := s.deps.Holds.Acquire(ctx, threadID)
	if err != nil {
		return modelsubmission.Submission{}, fmt.Errorf("prompt: send: %w", err)
	}
	defer hold.Release()
	if err := s.deps.Selector.Validate(ctx, threadID, provider, selection); err != nil {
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
		providerID, launches, err := s.deliveryLaunch(record, provider)
		if err != nil {
			return modelsubmission.Submission{}, true, err
		}
		if !launches {
			return modelsubmission.Submission{}, false, s.deps.Selector.Commit(ctx, threadID, selection)
		}
		submission, err := s.launchForDelivery(ctx, hold, record, requestID, text, providerID, selection)
		return submission, true, err
	}
	return s.deps.Sender.Held(ctx, hold, threadID, text, clientRequestID, admit)
}
