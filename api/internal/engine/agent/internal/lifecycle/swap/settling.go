package swap

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
)

type settling struct {
	live table.Table[runlive.RunnerExit]
}

func NewSwitchSettled(
	live table.Table[runlive.RunnerExit],
) SwitchSettled {
	return &settling{live: live}
}

func (s *settling) Wait(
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
