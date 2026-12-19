package stream

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

func (s *SourceSpace) threadFrame(
	ctx context.Context,
	view model.TreeThreadView,
) (
	frame wire.Frame,
	err error,
) {
	info, err := s.threads.Get(ctx, thread.ID(view.Thread))
	if err != nil {
		return wire.Frame{}, fmt.Errorf("stream: thread %s info: %w", view.Thread, err)
	}
	return entityFrame(SpaceThreadKind, view.Thread, spaceThreadOf(view, info))
}
