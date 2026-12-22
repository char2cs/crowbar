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
	holder  Holder

	mu       sync.Mutex
	opened   string
	threads  map[thread.ID]struct{}
	folders  map[model.FolderKey]struct{}
	releases []func()
	ordinal  int
}

func New(
	holder Holder,
	writes keyed.Writer,
	operation string,
) State {
	return newState(holder, writes, operation)
}

func NewPrepare(
	holder Holder,
	writes keyed.Writer,
	operation string,
) State {
	state := newState(holder, writes, operation)
	state.prepare = true
	return state
}

func newState(
	holder Holder,
	writes keyed.Writer,
	operation string,
) (
	state *callState,
) {
	state = &callState{
		writes:  writes,
		holder:  holder,
		threads: map[thread.ID]struct{}{},
		folders: map[model.FolderKey]struct{}{},
	}
	state.recordOperation(operation)
	return state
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
	if id != "" {
		s.releases = append(s.releases, s.holder.Hold(id))
	}
}

func (s *callState) Release() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, release := range s.releases {
		release()
	}
	s.releases = nil
}

func (s *callState) holdOpen() (release func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.opened == "" {
		return nil
	}
	return s.holder.Hold(s.opened)
}

func (s *callState) prepared() bool {
	return s.prepare
}
