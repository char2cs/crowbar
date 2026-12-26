package relay

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/late"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/starter"
)

type promptDeliverer struct {
	send *late.Late[func(
		ctx context.Context,
		threadID string,
		text string,
		requestID string,
		providerID string,
		chosen *selection.Chat,
	) (
		submission.Submission,
		error,
	)]
}

func NewPrompts(
	send *late.Late[func(
		ctx context.Context,
		threadID string,
		text string,
		requestID string,
		providerID string,
		chosen *selection.Chat,
	) (
		submission.Submission,
		error,
	)],
) starter.Prompts {
	return promptDeliverer{send: send}
}

func (p promptDeliverer) Deliver(
	ctx context.Context,
	threadID string,
	text string,
) error {
	send, err := p.send.Get()
	if err != nil {
		return fmt.Errorf("agent: deliver prompt: %w", err)
	}
	if _, err = send(ctx, threadID, text, uuid.NewString(), "", nil); err != nil {
		return fmt.Errorf("agent: deliver prompt: %w", err)
	}
	return nil
}
