package space

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/thread"
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func (s *SourceSpace) threadFrame(
	ctx context.Context,
	view model.TreeThreadView,
) (
	frame event.Frame,
	err error,
) {
	info, err := s.threads.Get(ctx, domain.ThreadID(view.Thread))
	if err != nil {
		return event.Frame{}, fmt.Errorf("stream: thread %s info: %w", view.Thread, err)
	}
	return EntityFrame(SpaceThreadKind, view.Thread, thread.Of(view, info))
}
