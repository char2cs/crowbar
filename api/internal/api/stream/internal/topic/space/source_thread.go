package space

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/thread"
	"github.com/char2cs/crowbar/api/internal/app/model/folderview"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

func (s *Source) threadFrame(
	ctx context.Context,
	view folderview.ThreadView,
) (
	frame wire.Frame,
	found bool,
	err error,
) {
	info, err := s.threads.Get(ctx, domainthread.ID(view.Thread))
	if problem.CodeOf(err) == problem.NotFound {
		return goneFrame(string(wire.KindThread), view.Thread), false, nil
	}
	if err != nil {
		return wire.Frame{}, false, fmt.Errorf("stream: thread %s info: %w", view.Thread, err)
	}
	frame, err = EntityFrame(string(wire.KindThread), view.Thread, thread.Of(view, info))
	return frame, err == nil, err
}
