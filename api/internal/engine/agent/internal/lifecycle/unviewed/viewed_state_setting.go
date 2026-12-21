package unviewed

import (
	"sync"
)

type viewedState struct {
	mu      sync.Mutex
	threads map[string]struct{}
}

func NewViewedState() ViewedState {
	return &viewedState{threads: map[string]struct{}{}}
}

func (s *viewedState) Add(
	threadID string,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.threads[threadID] = struct{}{}
}

func (s *viewedState) Remove(
	threadID string,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.threads, threadID)
}

func (s *viewedState) Has(
	threadID string,
) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.threads[threadID]
	return ok
}
