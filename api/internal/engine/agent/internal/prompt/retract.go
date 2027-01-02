package prompt

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/retractor"
)

func (p *Prompt) Retract(
	ctx context.Context,
	threadID string,
	requestID string,
) (
	retractor.Result,
	error,
) {
	return p.retractor.Retract(ctx, threadID, requestID)
}

func (p *Prompt) Unqueue(
	ctx context.Context,
	threadID string,
	requestID string,
) (
	retractor.Result,
	error,
) {
	return p.retractor.Unqueue(ctx, threadID, requestID)
}

func (p *Prompt) SettleOnBoot(
	ctx context.Context,
) error {
	return p.settler.OnBoot(ctx)
}
