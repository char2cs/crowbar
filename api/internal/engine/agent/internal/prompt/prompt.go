package prompt

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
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
	domain.AgentPromptSubmission,
	error,
) {
	hold, park, err := p.deps.Holds.Acquire(ctx, threadID)
	if err != nil {
		return domain.AgentPromptSubmission{}, fmt.Errorf("prompt: send: %w", err)
	}
	defer hold.Release()
	return p.sendHeld(ctx, Held{Hold: hold, Park: park}, threadID, text, clientRequestID, nil)
}
