package record

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/late"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/remover"
)

type threadStopper struct {
	stop *late.Late[halt.Thread]
}

func NewThreadStopper(
	stop *late.Late[halt.Thread],
) remover.Stopper {
	return threadStopper{stop: stop}
}

func (t threadStopper) Stop(
	ctx context.Context,
	threadID string,
) error {
	stop, err := t.stop.Get()
	if err != nil {
		return fmt.Errorf("agent: stop thread %s: %w", threadID, err)
	}
	return stop.Stop(ctx, threadID)
}
