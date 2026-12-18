package presence

import (
	"context"
	"sync"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrMemberClosed = problem.New(problem.Unavailable, "stream: presence member closed")

type PresenceMember struct {
	presence *Presence

	mu     sync.Mutex
	joined map[scope.Scope]bool
	closed bool
}

func NewPresenceMember(
	presence *Presence,
) *PresenceMember {
	return &PresenceMember{presence: presence, joined: map[scope.Scope]bool{}}
}

func (m *PresenceMember) Join(
	ctx context.Context,
	scope scope.Scope,
) (
	err error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return ErrMemberClosed
	}
	if m.joined[scope] {
		return nil
	}
	if err := m.presence.Join(ctx, scope); err != nil {
		return err
	}
	m.joined[scope] = true
	return nil
}

func (m *PresenceMember) Leave(
	ctx context.Context,
	scope scope.Scope,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.joined[scope] {
		return
	}
	delete(m.joined, scope)
	m.presence.Leave(ctx, scope)
}

func (m *PresenceMember) Close(
	ctx context.Context,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closed = true
	for scope := range m.joined {
		m.presence.Leave(ctx, scope)
	}
	clear(m.joined)
}
