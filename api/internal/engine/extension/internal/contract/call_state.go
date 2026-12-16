package contract

import (
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type CallState struct {
	writes  *KeyedWrites
	prepare bool

	mu      sync.Mutex
	opened  string
	threads map[domain.ThreadID]struct{}
	folders map[model.FolderKey]struct{}
	ordinal int
}

func (c *Contract) callState(
	built model.Context,
) *CallState {
	return &CallState{
		writes:  c.KeyedWrites(built.IdempotencyKey),
		opened:  built.Operation,
		threads: map[domain.ThreadID]struct{}{},
		folders: map[model.FolderKey]struct{}{},
	}
}

func (c *Contract) prepareState(
	built model.Context,
) *CallState {
	state := c.callState(built)
	state.prepare = true
	return state
}

func (s *CallState) recordThread(
	id domain.ThreadID,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.threads[id] = struct{}{}
}

func (s *CallState) createdThread(
	id domain.ThreadID,
) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, created := s.threads[id]
	return created
}

func (s *CallState) recordFolder(
	key model.FolderKey,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.folders[key] = struct{}{}
}

func (s *CallState) createdFolder(
	key model.FolderKey,
) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, created := s.folders[key]
	return created
}

func (s *CallState) nextOrdinal() (ordinal int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ordinal = s.ordinal
	s.ordinal++
	return ordinal
}

func (s *CallState) openOperation() (id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.opened
}

func (s *CallState) recordOperation(
	id string,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.opened = id
}
