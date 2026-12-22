package space

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/thread"
	"github.com/char2cs/crowbar/api/internal/app/model/folderview"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

func (s *Source) threadFrame(
	ctx context.Context,
	view folderview.ThreadView,
) (
	frame wire.Frame,
	err error,
) {
	info, err := s.threads.Get(ctx, domainthread.ID(view.Thread))
	if err != nil {
		return wire.Frame{}, fmt.Errorf("stream: thread %s info: %w", view.Thread, err)
	}
	return EntityFrame(string(wire.KindThread), view.Thread, thread.Of(view, info))
}
