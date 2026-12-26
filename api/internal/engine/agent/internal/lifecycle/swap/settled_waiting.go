package swap

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
)

type settledWaiting struct {
	live table.Table[runnerexit.Exit]
}

func NewSettled(
	live table.Table[runnerexit.Exit],
) Settled {
	return &settledWaiting{live: live}
}

func (s *settledWaiting) Wait(
	ctx context.Context,
	hold lease.Hold,
	threadID string,
) error {
	for {
		view, ok := s.live.View(threadID)
		if !ok || !view.Exiting {
			return nil
		}
		err := hold.Outside(ctx, func() error {
			_, _, awaitErr := s.live.AwaitDormant(ctx, threadID)
			return awaitErr
		})
		if err != nil {
			return fmt.Errorf("lifecycle: switch provider: %w", err)
		}
	}
}
