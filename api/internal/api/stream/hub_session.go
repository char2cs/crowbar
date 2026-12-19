package stream

import (
	"context"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

type hubSession struct {
	hub    *Hub
	conn   *Connection
	filter *Filter
	member *PresenceMember
	tasks  sync.WaitGroup

	mu      sync.Mutex
	joins   map[string]*ReadJoin
	follows map[string]context.CancelFunc
}

func newHubSession(
	hub *Hub,
	conn *Connection,
) *hubSession {
	return &hubSession{
		hub:     hub,
		conn:    conn,
		filter:  NewFilter(),
		member:  NewPresenceMember(hub.presence),
		joins:   map[string]*ReadJoin{},
		follows: map[string]context.CancelFunc{},
	}
}

func (s *hubSession) Sub(
	ctx context.Context,
	req wire.Request,
) {
	scope, err := s.hub.admission.Admit(ctx, req.Scope, s.filter)
	if err != nil {
		s.conn.Push(Refusal(req.Scope, err))
		return
	}
	name := scope.String()
	if !s.hub.serves(scope.Kind) {
		s.conn.Push(Refusal(name, ErrNoSource))
		return
	}
	if !s.conn.ClaimSnapshot(name) {
		return
	}
	if err := s.member.Join(ctx, scope); err != nil {
		s.conn.EndSnapshot(name)
		s.conn.Push(Refusal(name, err))
		return
	}
	ctx = wire.WithWindowBytes(ctx, req.Bytes)
	if scope.Kind == ScopeChat {
		s.follow(ctx, scope, req.Since)
		return
	}
	s.read(ctx, scope)
}

func (s *hubSession) Unsub(
	scope string,
) {
	parsed, err := ParseScope(scope)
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
	scope Scope,
) {
	name := scope.String()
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
	s.member.Leave(ctx, scope)
}

func (s *hubSession) joinOf(
	name string,
) (
	join *ReadJoin,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.joins[name]
}
