package hub

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/join"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

func (s *hubSession) deliver(
	ctx context.Context,
	fact event.Fact,
) {
	for _, closed := range s.filter.Resync(fact) {
		s.resync(closed)
	}
	for _, name := range s.filter.Matching(fact) {
		s.offerFact(ctx, name, fact)
	}
}

func (s *hubSession) publish(
	f wire.Frame,
) {
	if !s.filter.Wants(f) {
		return
	}
	join := s.joinOf(f.Scope)
	if join == nil {
		return
	}
	s.offer(join, read.Delta{Frame: f})
}

func (s *hubSession) resync(
	closed wire.Frame,
) {
	s.mu.Lock()
	delete(s.joins, closed.Scope)
	s.mu.Unlock()
	s.conn.Purge(closed.Scope)
	s.conn.Push(closed)
}

func (s *hubSession) offerFact(
	ctx context.Context,
	name string,
	fact event.Fact,
) {
	join := s.joinOf(name)
	scope, err := scope.Parse(name)
	deltas, listed := s.hub.deltas[scope.Kind]
	unroutable := join == nil || err != nil
	if unroutable || !listed {
		return
	}
	held, err := deltas.Deltas(ctx, scope, fact)
	if err != nil {
		slog.WarnContext(ctx, "stream: fact to deltas", "scope", name, "fact", fact.Name, "err", err)
		s.conn.Close(wire.CloseResync, closeReasonResync)
		return
	}
	for _, d := range held {
		s.offer(join, d)
	}
}

func (s *hubSession) offer(
	join join.Join,
	d read.Delta,
) {
	if !join.Offer(d) {
		s.conn.Close(wire.CloseResync, closeReasonResync)
	}
}
