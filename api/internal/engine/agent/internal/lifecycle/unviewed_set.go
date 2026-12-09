package lifecycle

import "sync"

type UnviewedSet struct {
	mu      sync.Mutex
	threads map[string]struct{}
}

func NewUnviewedSet() *UnviewedSet {
	return &UnviewedSet{threads: map[string]struct{}{}}
}

func (s *UnviewedSet) Add(
	threadID string,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.threads[threadID] = struct{}{}
}

func (s *UnviewedSet) Remove(
	threadID string,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.threads, threadID)
}

func (s *UnviewedSet) Has(
	threadID string,
) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.threads[threadID]
	return ok
}
