package unviewed

import (
	"sync"
)

type Set interface {
	Add(
		threadID string,
	)
	Remove(
		threadID string,
	)
	Has(
		threadID string,
	) bool
}

type set struct {
	mu      sync.Mutex
	threads map[string]struct{}
}

func NewSet() Set {
	return &set{threads: map[string]struct{}{}}
}

func (s *set) Add(
	threadID string,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.threads[threadID] = struct{}{}
}

func (s *set) Remove(
	threadID string,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.threads, threadID)
}

func (s *set) Has(
	threadID string,
) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.threads[threadID]
	return ok
}
