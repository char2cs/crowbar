package relay

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/late"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/starter"
)

type promptDeliverer struct {
	begin *late.Late[func(
		ctx context.Context,
		threadID string,
		requestID string,
		text string,
	) error]
}

func NewPrompts(
	begin *late.Late[func(
		ctx context.Context,
		threadID string,
		requestID string,
		text string,
	) error],
) starter.Prompts {
	return promptDeliverer{begin: begin}
}

func (p promptDeliverer) Deliver(
	ctx context.Context,
	threadID string,
	requestID string,
	text string,
) error {
	begin, err := p.begin.Get()
	if err != nil {
		return fmt.Errorf("agent: deliver prompt: %w", err)
	}
	if err = begin(ctx, threadID, requestID, text); err != nil {
		return fmt.Errorf("agent: deliver prompt: %w", err)
	}
	return nil
}
