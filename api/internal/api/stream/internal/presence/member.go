package presence

import (
	"context"
	"fmt"
	"sync"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
)

type Member struct {
	presence *Registry

	mu     sync.Mutex
	joined map[subscription.Scope]chan struct{}
	closed bool
}

func NewMember(
	presence *Registry,
) *Member {
	return &Member{presence: presence, joined: map[subscription.Scope]chan struct{}{}}
}

func (m *Member) Join(
	ctx context.Context,
	scope subscription.Scope,
) (
	err error,
) {
	for {
		entry, mine, err := m.claim(ctx, scope)
		if err != nil {
			return err
		}
		if mine {
			return m.enter(ctx, scope, entry)
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("stream: join %s: %w", scope, ctx.Err())
		case <-entry:
		}
		if m.holds(scope, entry) {
			return nil
		}
	}
}

func (m *Member) Leave(
	ctx context.Context,
	scope subscription.Scope,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	entry, held := m.joined[scope]
	if !held {
		return
	}
	delete(m.joined, scope)
	m.leaveEntered(ctx, scope, entry)
}

func (m *Member) Close(
	ctx context.Context,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closed = true
	for scope, entry := range m.joined {
		m.leaveEntered(ctx, scope, entry)
	}
	clear(m.joined)
}

func (m *Member) claim(
	ctx context.Context,
	scope subscription.Scope,
) (
	entry chan struct{},
	mine bool,
	err error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return nil, false, ErrMemberClosed
	}
	if ctx.Err() != nil {
		return nil, false, fmt.Errorf("stream: join %s: %w", scope, ctx.Err())
	}
	if held, ok := m.joined[scope]; ok {
		return held, false, nil
	}
	entry = make(chan struct{})
	m.joined[scope] = entry
	return entry, true, nil
}

func (m *Member) enter(
	ctx context.Context,
	scope subscription.Scope,
	entry chan struct{},
) (
	err error,
) {
	err = m.presence.Join(ctx, scope)
	m.mu.Lock()
	defer m.mu.Unlock()
	defer close(entry)
	if m.joined[scope] != entry {
		return m.left(ctx, scope, err)
	}
	if err != nil {
		delete(m.joined, scope)
		return err
	}
	return nil
}

func (m *Member) left(
	ctx context.Context,
	scope subscription.Scope,
	joinErr error,
) (
	err error,
) {
	if joinErr == nil {
		m.presence.Leave(ctx, scope)
	}
	if m.closed {
		return ErrMemberClosed
	}
	return fmt.Errorf("stream: join %s: left while joining: %w", scope, context.Canceled)
}

func (m *Member) holds(
	scope subscription.Scope,
	entry chan struct{},
) (
	held bool,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.joined[scope] == entry
}

func (m *Member) leaveEntered(
	ctx context.Context,
	scope subscription.Scope,
	entry chan struct{},
) {
	select {
	case <-entry:
		m.presence.Leave(ctx, scope)
	default:
	}
}
