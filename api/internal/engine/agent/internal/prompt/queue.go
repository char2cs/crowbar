package prompt

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
)

func (p *Prompt) SendOrQueue(
	ctx context.Context,
	threadID string,
	text string,
	clientRequestID string,
	provider string,
	chosen *selection.Chat,
) (
	submission.Submission,
	error,
) {
	defer p.flights.Enter(threadID, clientRequestID)()
	return p.queue.Send(ctx, threadID, text, clientRequestID, provider, chosen)
}

func (p *Prompt) Begin(
	ctx context.Context,
	threadID string,
	requestID string,
	text string,
) error {
	return p.queue.Begin(ctx, threadID, requestID, text)
}

func (p *Prompt) DrainQueue(
	ctx context.Context,
	threadID string,
) (
	sent bool,
	err error,
) {
	return p.queue.Drain(ctx, threadID)
}

func (p *Prompt) ReleaseQueue(
	ctx context.Context,
	threadID string,
) error {
	return p.queue.Release(ctx, threadID)
}

func (p *Prompt) HoldQueueOnBoot(
	ctx context.Context,
) error {
	return p.queue.OnBoot(ctx)
}
