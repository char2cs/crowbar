package callstate

import (
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type State struct {
	writes  *keyed.Writes
	prepare bool

	mu      sync.Mutex
	opened  string
	threads map[domain.ThreadID]struct{}
	folders map[model.FolderKey]struct{}
	ordinal int
}

func New(
	writes *keyed.Writes,
	opened string,
) *State {
	return &State{
		writes:  writes,
		opened:  opened,
		threads: map[domain.ThreadID]struct{}{},
		folders: map[model.FolderKey]struct{}{},
	}
}

func NewPrepared(
	writes *keyed.Writes,
	opened string,
) *State {
	state := New(writes, opened)
	state.prepare = true
	return state
}

func (s *State) recordThread(
	id domain.ThreadID,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.threads[id] = struct{}{}
}

func (s *State) createdThread(
	id domain.ThreadID,
) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, created := s.threads[id]
	return created
}

func (s *State) recordFolder(
	key model.FolderKey,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.folders[key] = struct{}{}
}

func (s *State) createdFolder(
	key model.FolderKey,
) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, created := s.folders[key]
	return created
}

func (s *State) nextOrdinal() (ordinal int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ordinal = s.ordinal
	s.ordinal++
	return ordinal
}

func (s *State) openOperation() (id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.opened
}

func (s *State) recordOperation(
	id string,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.opened = id
}
