package hub

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/join"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const closeReasonResync = "resync"

func (s *hubSession) read(
	ctx context.Context,
	at scope.Scope,
) {
	join := join.NewReadJoin(at, s.conn)
	s.mu.Lock()
	s.joins[at.String()] = join
	s.mu.Unlock()
	s.filter.Hold(at)
	if err := s.hub.read.Subscribe(ctx, at, s.hub.reads[at.Kind], join); err != nil {
		s.failRead(ctx, at, err)
	}
}

func (s *hubSession) failRead(
	ctx context.Context,
	at scope.Scope,
	err error,
) {
	if problem.CodeOf(err) != problem.NotFound {
		s.conn.Close(event.CloseResync, closeReasonResync)
		return
	}
	s.release(ctx, at)
	s.conn.Push(scope.Refusal(at.String(), err))
}
