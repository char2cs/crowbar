package agent

import (
	"context"

	threadthread "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type threadSettings struct {
	thread *threadthread.Thread
}

func (t threadSettings) Commit(
	ctx context.Context,
	threadID string,
	model string,
	effort string,
) error {
	return t.thread.SetSelection(ctx, threadID, model, effort)
}

func (t threadSettings) Move(
	ctx context.Context,
	threadID string,
	surface string,
) error {
	return t.thread.SetSurface(ctx, threadID, surface)
}
