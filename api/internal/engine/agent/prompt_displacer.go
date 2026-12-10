package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

type promptDisplacer struct {
	ender *lifecycle.ProcessEnder
}

func (p promptDisplacer) MarkDisplaced(
	threadID string,
) {
	p.ender.MarkOutgoingEnding(threadID)
}

func (p promptDisplacer) QuitOutgoing(
	ctx context.Context,
	threadID string,
) error {
	return p.ender.QuitOutgoingCLI(ctx, threadID)
}
