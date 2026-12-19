package stream

import (
	"maps"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

type Sessions struct {
	mu   sync.Mutex
	held map[*hubSession]struct{}
}

func NewSessions() *Sessions {
	return &Sessions{held: map[*hubSession]struct{}{}}
}

func (s *Sessions) Publish(
	f wire.Frame,
) {
	for _, session := range s.all() {
		session.publish(f)
	}
}

func (s *Sessions) add(
	session *hubSession,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.held[session] = struct{}{}
}

func (s *Sessions) remove(
	session *hubSession,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.held, session)
}

func (s *Sessions) all() (
	sessions []*hubSession,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Collect(maps.Keys(s.held))
}
