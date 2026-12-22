package relay

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/late"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/starter"
)

type promptSubmitter struct {
	send *late.Late[func(
		ctx context.Context,
		threadID string,
		text string,
		requestID string,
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
	) (
		submission.Submission,
		error,
	)],
) starter.Prompts {
	return promptSubmitter{send: send}
}

func NewSubmit(
	send *late.Late[func(
		ctx context.Context,
		threadID string,
		text string,
		requestID string,
	) (
		submission.Submission,
		error,
	)],
) func(
	ctx context.Context,
	threadID string,
	text string,
	requestID string,
) error {
	return promptSubmitter{send: send}.submit
}

func (p promptSubmitter) submit(
	ctx context.Context,
	threadID string,
	text string,
	requestID string,
) error {
	send, err := p.send.Get()
	if err != nil {
		return fmt.Errorf("agent: submit prompt: %w", err)
	}
	_, err = send(ctx, threadID, text, requestID)
	return err
}

func (p promptSubmitter) Deliver(
	ctx context.Context,
	threadID string,
	text string,
) error {
	return p.submit(ctx, threadID, text, uuid.NewString())
}
