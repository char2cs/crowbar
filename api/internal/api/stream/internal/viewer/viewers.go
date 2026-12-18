package viewer

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/emitter"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type Viewers struct {
	runs    ViewersRuns
	emitter emitter.PresenceEmitter
}

func NewViewers(
	runs ViewersRuns,
	emitter emitter.PresenceEmitter,
) *Viewers {
	return &Viewers{runs: runs, emitter: emitter}
}

func (v *Viewers) Start(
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

func (v *Viewers) Stop(
	ctx context.Context,
	threadID string,
) {
	v.runs.Unviewed(context.WithoutCancel(ctx), threadID)
}
