package unviewed

import (
	"sync"
)

type setting struct {
	mu      sync.Mutex
	threads map[string]struct{}
}

func NewViewedState() ViewedState {
	return &setting{threads: map[string]struct{}{}}
}

func (s *setting) Add(
	threadID string,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.threads[threadID] = struct{}{}
}

func (s *setting) Remove(
	threadID string,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.threads, threadID)
}

func (s *setting) Has(
	threadID string,
) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.threads[threadID]
	return ok
}
