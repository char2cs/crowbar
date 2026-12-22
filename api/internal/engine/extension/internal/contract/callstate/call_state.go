package callstate

import (
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type callState struct {
	writes  keyed.Writer
	prepare bool

	mu      sync.Mutex
	opened  string
	threads map[thread.ID]struct{}
	folders map[model.FolderKey]struct{}
	ordinal int
}

func New(
	writes keyed.Writer,
	operation string,
) State {
	return newState(writes, operation)
}

func NewPrepare(
	writes keyed.Writer,
	operation string,
) State {
	state := newState(writes, operation)
	state.prepare = true
	return state
}

func newState(
	writes keyed.Writer,
	operation string,
) *callState {
	return &callState{
		writes:  writes,
		opened:  operation,
		threads: map[thread.ID]struct{}{},
		folders: map[model.FolderKey]struct{}{},
	}
}

func (s *callState) recordThread(
	id thread.ID,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.threads[id] = struct{}{}
}

func (s *callState) createdThread(
	id thread.ID,
) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, created := s.threads[id]
	return created
}

func (s *callState) recordFolder(
	key model.FolderKey,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.folders[key] = struct{}{}
}

func (s *callState) createdFolder(
	key model.FolderKey,
) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, created := s.folders[key]
	return created
}

func (s *callState) nextOrdinal() (ordinal int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ordinal = s.ordinal
	s.ordinal++
	return ordinal
}

func (s *callState) openOperation() (id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.opened
}

func (s *callState) recordOperation(
	id string,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.opened = id
}

func (s *callState) prepared() bool {
	return s.prepare
}
