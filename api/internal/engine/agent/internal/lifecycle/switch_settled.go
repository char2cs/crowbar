package lifecycle

import (
	"context"
	"fmt"

	threadhold "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
)

type SwitchSettled struct {
	live *RunnerLive
}

func NewSwitchSettled(
	live *RunnerLive,
) *SwitchSettled {
	return &SwitchSettled{live: live}
}

func (s *SwitchSettled) Wait(
	ctx context.Context,
	hold *threadhold.Hold,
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
