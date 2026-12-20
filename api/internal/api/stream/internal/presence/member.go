package presence

import (
	"context"
	"sync"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
)

type Member struct {
	presence *Registry

	mu     sync.Mutex
	joined map[scope.Scope]bool
	closed bool
}

func NewMember(
	presence *Registry,
) *Member {
	return &Member{presence: presence, joined: map[scope.Scope]bool{}}
}

func (m *Member) Join(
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

func (m *Member) Leave(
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

func (m *Member) Close(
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
