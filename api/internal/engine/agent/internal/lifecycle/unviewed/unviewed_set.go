package unviewed

import (
	"sync"
)

type Set struct {
	mu      sync.Mutex
	threads map[string]struct{}
}

func NewSet() *Set {
	return &Set{threads: map[string]struct{}{}}
}

func (s *Set) Add(
	threadID string,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.threads[threadID] = struct{}{}
}

func (s *Set) Remove(
	threadID string,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.threads, threadID)
}

func (s *Set) Has(
	threadID string,
) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.threads[threadID]
	return ok
}
