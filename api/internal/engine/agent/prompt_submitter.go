package agent

import (
	"context"

	"github.com/google/uuid"
)

type promptSubmitter struct {
	root *stages
}

func (p promptSubmitter) Submit(
	ctx context.Context,
	threadID string,
	text string,
	requestID string,
) error {
	_, err := p.root.prompt.prompt.Send(ctx, threadID, text, requestID)
	return err
}

func (p promptSubmitter) Deliver(
	ctx context.Context,
	threadID string,
	text string,
) error {
	_, err := p.root.prompt.prompt.SendWithSwitch(ctx, threadID, text, uuid.NewString(), "", nil)
	return err
}
