package send

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
)

func (s *Sender) settledRunner(
	ctx context.Context,
	held *hold.Hold,
	threadID string,
) (
	runner session.Runner,
	live bool,
	err error,
) {
	for {
		view, ok := s.deps.Settling.View(threadID)
		if !ok || !view.Exiting {
			return view.Runner, ok, nil
		}
		err = held.Outside(ctx, func() error {
			_, _, awaitErr := s.deps.Settling.AwaitDormant(ctx, threadID)
			return awaitErr
		})
		if err != nil {
			return session.Runner{}, false, err
		}
	}
}
