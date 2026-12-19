package hub

import (
	"context"
	"sync"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/conn"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/filter"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/join"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

type hubSession struct {
	hub    *streamHub
	conn   conn.Connection
	filter filter.Filter
	member presence.Member
	tasks  sync.WaitGroup

	mu      sync.Mutex
	joins   map[string]join.Join
	follows map[string]context.CancelFunc
}

func newHubSession(
	hub *streamHub,
	conn conn.Connection,
) *hubSession {
	return &hubSession{
		hub:     hub,
		conn:    conn,
		filter:  filter.New(),
		member:  presence.NewMember(hub.presence),
		joins:   map[string]join.Join{},
		follows: map[string]context.CancelFunc{},
	}
}

func (s *hubSession) Sub(
	ctx context.Context,
	req wire.Request,
) {
	at, err := s.hub.admission.Admit(ctx, req.Scope, s.filter)
	if err != nil {
		s.conn.Push(scope.Refusal(req.Scope, err))
		return
	}
	name := at.String()
	if !s.hub.serves(at.Kind) {
		s.conn.Push(scope.Refusal(name, ErrNoSource))
		return
	}
	if !s.conn.ClaimSnapshot(name) {
		return
	}
	if err := s.member.Join(ctx, at); err != nil {
		s.conn.EndSnapshot(name)
		s.conn.Push(scope.Refusal(name, err))
		return
	}
	ctx = wire.WithWindowBytes(ctx, req.Bytes)
	if at.Kind == scope.Chat {
		s.follow(ctx, at, req.Since)
		return
	}
	s.read(ctx, at)
}

func (s *hubSession) Unsub(
	at string,
) {
	parsed, err := scope.Parse(at)
	if err != nil {
		return
	}
	s.release(context.Background(), parsed)
}

func (s *hubSession) Close() {
	s.hub.sessions.remove(s)
	s.member.Close(context.Background())
	s.mu.Lock()
	for _, cancel := range s.follows {
		cancel()
	}
	s.mu.Unlock()
	s.tasks.Wait()
}

func (s *hubSession) release(
	ctx context.Context,
	at scope.Scope,
) {
	name := at.String()
	s.mu.Lock()
	cancel := s.follows[name]
	delete(s.follows, name)
	delete(s.joins, name)
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	s.filter.Release(name)
	s.conn.EndSnapshot(name)
	s.member.Leave(ctx, at)
}

func (s *hubSession) joinOf(
	name string,
) (
	join join.Join,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.joins[name]
}
