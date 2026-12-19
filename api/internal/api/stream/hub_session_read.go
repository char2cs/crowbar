package stream

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const closeReasonResync = "resync"

func (s *hubSession) read(
	ctx context.Context,
	scope Scope,
) {
	join := NewReadJoin(scope, s.conn)
	s.mu.Lock()
	s.joins[scope.String()] = join
	s.mu.Unlock()
	s.filter.Hold(scope)
	if err := s.hub.read.Subscribe(ctx, scope, s.hub.reads[scope.Kind], join); err != nil {
		s.failRead(ctx, scope, err)
	}
}

func (s *hubSession) failRead(
	ctx context.Context,
	scope Scope,
	err error,
) {
	if problem.CodeOf(err) != problem.NotFound {
		s.conn.Close(wire.CloseResync, closeReasonResync)
		return
	}
	s.release(ctx, scope)
	s.conn.Push(Refusal(scope.String(), err))
}
