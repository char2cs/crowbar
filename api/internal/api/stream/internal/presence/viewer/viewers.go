package viewer

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence/refcount"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type viewers struct {
	runs    Runs
	emitter presence.Emitter
}

func New(
	runs Runs,
	emitter presence.Emitter,
) refcount.Resource {
	return &viewers{runs: runs, emitter: emitter}
}

func (v *viewers) Start(
	ctx context.Context,
	threadID string,
) (
	err error,
) {
	fact := event.Fact{ID: uuid.NewString(), Name: event.ThreadOpened, Target: threadID}
	if err := v.emitter.Append(ctx, fact); err != nil {
		return fmt.Errorf("stream: thread %s opened: %w", threadID, err)
	}
	v.runs.Viewed(threadID)
	return nil
}

func (v *viewers) Stop(
	ctx context.Context,
	threadID string,
) {
	ctx = context.WithoutCancel(ctx)
	v.runs.Unviewed(ctx, threadID)
	fact := event.Fact{ID: uuid.NewString(), Name: event.ThreadClosed, Target: threadID}
	if err := v.emitter.Append(ctx, fact); err != nil {
		slog.WarnContext(ctx, "stream: thread closed", "thread", threadID, "err", err)
	}
}
