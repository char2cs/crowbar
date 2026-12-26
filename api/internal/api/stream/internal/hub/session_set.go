package hub

import (
	"maps"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

type SessionSet struct {
	mu   sync.Mutex
	held map[*hubSession]struct{}
}

func NewSessions() *SessionSet {
	return &SessionSet{held: map[*hubSession]struct{}{}}
}

func (s *SessionSet) Publish(
	f wire.Frame,
) {
	for _, session := range s.all() {
		session.publish(f)
	}
}

func (s *SessionSet) add(
	session *hubSession,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.held[session] = struct{}{}
}

func (s *SessionSet) remove(
	session *hubSession,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.held, session)
}

func (s *SessionSet) all() (
	sessions []*hubSession,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Collect(maps.Keys(s.held))
}
