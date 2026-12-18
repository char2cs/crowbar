package callstate

import (
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type State interface {
	sealed()
}

type state struct {
	writes  keyed.Writes
	prepare bool

	mu      sync.Mutex
	opened  string
	threads map[domain.ThreadID]struct{}
	folders map[model.FolderKey]struct{}
	ordinal int
}

func New(
	writes keyed.Writes,
	opened string,
) State {
	return newState(writes, opened)
}

func newState(
	writes keyed.Writes,
	opened string,
) *state {
	return &state{
		writes:  writes,
		opened:  opened,
		threads: map[domain.ThreadID]struct{}{},
		folders: map[model.FolderKey]struct{}{},
	}
}

func NewPrepared(
	writes keyed.Writes,
	opened string,
) State {
	prepared := newState(writes, opened)
	prepared.prepare = true
	return prepared
}

func (s *state) recordThread(
	id domain.ThreadID,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.threads[id] = struct{}{}
}

func (s *state) createdThread(
	id domain.ThreadID,
) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, created := s.threads[id]
	return created
}

func (s *state) recordFolder(
	key model.FolderKey,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.folders[key] = struct{}{}
}

func (s *state) createdFolder(
	key model.FolderKey,
) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, created := s.folders[key]
	return created
}

func (s *state) nextOrdinal() (ordinal int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ordinal = s.ordinal
	s.ordinal++
	return ordinal
}

func (s *state) openOperation() (id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.opened
}

func (s *state) recordOperation(
	id string,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.opened = id
}

func (s *state) sealed() {}
