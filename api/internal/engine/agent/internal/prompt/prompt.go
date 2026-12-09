package prompt

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type Prompt struct {
	deps Deps
}

func New(
	deps Deps,
) *Prompt {
	return &Prompt{deps: deps}
}

func (p *Prompt) Send(
	ctx context.Context,
	threadID string,
	text string,
	clientRequestID string,
) (
	model.AgentPromptSubmission,
	error,
) {
	hold, ctx, err := p.deps.Holds.Acquire(ctx, threadID)
	if err != nil {
		return model.AgentPromptSubmission{}, fmt.Errorf("prompt: send: %w", err)
	}
	defer hold.Release()
	return p.sendHeld(ctx, hold, threadID, text, clientRequestID, nil)
}
