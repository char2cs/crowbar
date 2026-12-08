package transcript

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func (r *Ingest) MatchTerminalNotice(
	ctx context.Context,
	providerID string,
	screen string,
) (
	model.TerminalNotice,
	bool,
) {
	screens, ok := r.deps.Screens.Screens(ctx, providerID)
	if !ok {
		return model.TerminalNotice{}, false
	}
	return screens.MatchTerminalNotice(screen)
}

func (r *Ingest) MatchTerminalPrompt(
	ctx context.Context,
	providerID string,
	screen string,
) (
	model.TerminalPrompt,
	bool,
) {
	screens, ok := r.deps.Screens.Screens(ctx, providerID)
	if !ok {
		return model.TerminalPrompt{}, false
	}
	return screens.MatchTerminalPrompt(screen)
}
