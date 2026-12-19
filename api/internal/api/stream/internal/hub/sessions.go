package hub

import (
	"maps"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

type Sessions interface {
	Publish(f wire.Frame)
	add(session *hubSession)
	remove(session *hubSession)
	all() (sessions []*hubSession)
}

type sessionSet struct {
	mu   sync.Mutex
	held map[*hubSession]struct{}
}

func NewSessions() Sessions {
	return &sessionSet{held: map[*hubSession]struct{}{}}
}

func (s *sessionSet) Publish(
	f wire.Frame,
) {
	for _, session := range s.all() {
		session.publish(f)
	}
}

func (s *sessionSet) add(
	session *hubSession,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.held[session] = struct{}{}
}

func (s *sessionSet) remove(
	session *hubSession,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.held, session)
}

func (s *sessionSet) all() (
	sessions []*hubSession,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Collect(maps.Keys(s.held))
}
