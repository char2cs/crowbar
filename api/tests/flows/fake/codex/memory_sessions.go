package codex

import "sync"

type memorySessions struct {
	mu    sync.Mutex
	known map[string]bool
}

func NewMemorySessions() Sessions {
	return &memorySessions{known: map[string]bool{}}
}

func (m *memorySessions) Known(
	id string,
) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.known[id]
}

func (m *memorySessions) Remember(
	id string,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if known, seen := m.known[id]; seen && !known {
		return nil
	}
	m.known[id] = true
	return nil
}

func (m *memorySessions) Refuse(
	id string,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.known[id] = false
	return nil
}
