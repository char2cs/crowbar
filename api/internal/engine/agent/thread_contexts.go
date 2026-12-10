package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot"
)

type threadContexts struct {
	handoff *snapshot.Handoff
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
