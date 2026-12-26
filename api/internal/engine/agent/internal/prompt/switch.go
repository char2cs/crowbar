package prompt

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
)

func (p *Prompt) SendWithSwitch(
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
	return p.switcher.Send(ctx, threadID, text, clientRequestID, provider, chosen)
}

func (p *Prompt) SetSelection(
	ctx context.Context,
	threadID string,
	modelID string,
	effort string,
) error {
	return p.selector.Set(ctx, threadID, modelID, effort)
}
