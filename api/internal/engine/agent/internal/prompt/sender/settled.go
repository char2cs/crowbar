package sender

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
)

func (s *Sender) settledRunner(
	ctx context.Context,
	held *lease.Hold,
	threadID string,
) (
	runner model.Runner,
	live bool,
	err error,
) {
	for {
		view, ok := s.deps.View(threadID)
		if !ok || !view.Exiting {
			return view.Runner, ok, nil
		}
		err = held.Outside(ctx, func() error {
			_, _, awaitErr := s.deps.AwaitDormant(ctx, threadID)
			return awaitErr
		})
		if err != nil {
			return model.Runner{}, false, err
		}
	}
}
