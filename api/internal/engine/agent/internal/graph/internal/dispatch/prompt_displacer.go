package dispatch

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/process"
)

type promptDisplacer struct {
	ender process.Displacing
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
