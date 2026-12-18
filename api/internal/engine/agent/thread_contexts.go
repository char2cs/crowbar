package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/handoff"
)

type threadContexts struct {
	handoff *handoff.Handoff
}

func (t threadContexts) Context(
	ctx context.Context,
	threadID string,
) (
	string,
	error,
) {
	return t.handoff.ThreadContext(ctx, threadID)
}
