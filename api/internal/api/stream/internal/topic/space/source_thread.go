package space

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/thread"
	"github.com/char2cs/crowbar/api/internal/app/model/folderview"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

func (s *Source) threadFrames(
	ctx context.Context,
	space string,
	views []folderview.ThreadView,
) (
	frames []wire.Frame,
	err error,
) {
	infos, err := s.threads.InSpace(ctx, space)
	if err != nil {
		return nil, fmt.Errorf("stream: threads of space %s: %w", space, err)
	}
	held := make(map[string]threadview.Info, len(infos))
	for _, info := range infos {
		held[info.ID.String()] = info
	}
	for _, view := range views {
		info, found := held[view.Thread]
		if !found {
			continue
		}
		frame, err := EntityFrame(string(wire.KindThread), view.Thread, thread.Of(view, info))
		if err != nil {
			return nil, err
		}
		frames = append(frames, frame)
	}
	return frames, nil
}

func (s *Source) threadFrame(
	ctx context.Context,
	view folderview.ThreadView,
) (
	frame wire.Frame,
	err error,
) {
	info, err := s.threads.Get(ctx, domainthread.ID(view.Thread))
	if problem.CodeOf(err) == problem.NotFound {
		return goneFrame(string(wire.KindThread), view.Thread), nil
	}
	if err != nil {
		return wire.Frame{}, fmt.Errorf("stream: thread %s info: %w", view.Thread, err)
	}
	return EntityFrame(string(wire.KindThread), view.Thread, thread.Of(view, info))
}
