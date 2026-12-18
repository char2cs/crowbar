package transcript

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
)

func (r *Ingest) MatchTerminalNotice(
	ctx context.Context,
	providerID string,
	screen string,
) (
	terminal.Notice,
	bool,
) {
	screens, ok := r.deps.Screens.Screens(ctx, providerID)
	if !ok {
		return terminal.Notice{}, false
	}
	return screens.MatchTerminalNotice(screen)
}

func (r *Ingest) MatchTerminalPrompt(
	ctx context.Context,
	providerID string,
	screen string,
) (
	terminal.Prompt,
	bool,
) {
	screens, ok := r.deps.Screens.Screens(ctx, providerID)
	if !ok {
		return terminal.Prompt{}, false
	}
	return screens.MatchTerminalPrompt(screen)
}
