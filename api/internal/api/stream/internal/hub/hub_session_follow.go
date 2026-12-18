package hub

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/follow"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/core/safego"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func (s *hubSession) follow(
	ctx context.Context,
	scope scope.Scope,
	since int64,
) {
	name := scope.String()
	if s.filter.Holds(name) {
		s.conn.EndSnapshot(name)
		return
	}
	followCtx, cancel := context.WithCancel(ctx)
	s.trackFollow(name, cancel)
	s.filter.Hold(scope)
	s.tasks.Go(func() {
		defer safego.Recover(follow.FollowTask)
		s.runFollow(followCtx, scope, since)
	})
}

func (s *hubSession) runFollow(
	ctx context.Context,
	scope scope.Scope,
	since int64,
) {
	err := follow.NewFollow(scope, s.conn).Run(ctx, s.hub.chat, since)
	if ctx.Err() != nil {
		return
	}
	s.release(ctx, scope)
	if err != nil {
		s.conn.Close(event.CloseResync, closeReasonResync)
	}
}

func (s *hubSession) trackFollow(
	name string,
	cancel context.CancelFunc,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.follows[name] = cancel
}
