package switcher

import (
	"context"
	"fmt"

	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	modelsubmission "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type switching struct {
	deps Deps
}

func New(
	deps Deps,
) Switcher {
	return &switching{deps: deps}
}

func (s *switching) Send(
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
	if err := s.deps.Validate(ctx, threadID, provider, selection); err != nil {
		return modelsubmission.Submission{}, err
	}
	admit := func(
		record modelrecord.Record,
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
			return modelsubmission.Submission{}, false, s.deps.Commit(ctx, threadID, selection)
		}
		submission, err := s.launchForDelivery(ctx, hold, record, requestID, text, providerID, selection)
		return submission, true, err
	}
	return s.deps.Held(ctx, hold, threadID, text, clientRequestID, admit)
}
