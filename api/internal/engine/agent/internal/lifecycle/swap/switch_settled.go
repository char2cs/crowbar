package swap

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type SwitchSettled struct {
	Live *live.RunnerLive
}

func NewSwitchSettled(
	live *live.RunnerLive,
) *SwitchSettled {
	return &SwitchSettled{Live: live}
}

func (s *SwitchSettled) Wait(
	ctx context.Context,
	hold *thread.LiveHold,
	threadID string,
) error {
	for {
		view, ok := s.Live.View(threadID)
		if !ok || !view.Exiting {
			return nil
		}
		err := hold.Outside(ctx, func() error {
			_, _, awaitErr := s.Live.AwaitDormant(ctx, threadID)
			return awaitErr
		})
		if err != nil {
			return fmt.Errorf("lifecycle: switch provider: %w", err)
		}
	}
}
