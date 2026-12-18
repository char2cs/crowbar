package swap

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type SwitchSettled interface {
	Wait(
		ctx context.Context,
		hold *thread.LiveHold,
		threadID string,
	) error
}

type switchSettled struct {
	live *live.RunnerLive
}

func NewSwitchSettled(
	live *live.RunnerLive,
) SwitchSettled {
	return &switchSettled{live: live}
}

func (s *switchSettled) Wait(
	ctx context.Context,
	hold *thread.LiveHold,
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
