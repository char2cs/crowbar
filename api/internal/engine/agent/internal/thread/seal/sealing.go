package seal

import "sync"

type sealing struct {
	mu     sync.Mutex
	sealed map[string]bool
}

func NewBook() Book {
	return &sealing{sealed: map[string]bool{}}
}

func (s *sealing) Seal(
	threadID string,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sealed[threadID] = true
}

func (s *sealing) Unseal(
	threadID string,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sealed, threadID)
}

func (s *sealing) Sealed(
	threadID string,
) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sealed[threadID]
}
