package unviewed

import (
	"sync"
)

type viewedStateSetting struct {
	mu      sync.Mutex
	threads map[string]struct{}
}

func NewViewedState() ViewedState {
	return &viewedStateSetting{threads: map[string]struct{}{}}
}

func (s *viewedStateSetting) Add(
	threadID string,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.threads[threadID] = struct{}{}
}

func (s *viewedStateSetting) Remove(
	threadID string,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.threads, threadID)
}

func (s *viewedStateSetting) Has(
	threadID string,
) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.threads[threadID]
	return ok
}
