package wake

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/late"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/due"
)

type queueWake struct {
	queue *late.Late[due.Drive]
}

func NewQueueWake(
	queue *late.Late[due.Drive],
) func(
	ctx context.Context,
	threadID string,
) {
	return queueWake{queue: queue}.wake
}

func (w queueWake) wake(
	ctx context.Context,
	threadID string,
) {
	queue, err := w.queue.Get()
	if err != nil {
		slog.ErrorContext(ctx, "agent: wake the queue", "thread", threadID, "err", err)
		return
	}
	queue.Later(ctx, threadID)
}
