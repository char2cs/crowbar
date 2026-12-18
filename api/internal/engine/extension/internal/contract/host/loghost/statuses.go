package loghost

import (
	"context"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Statuses struct {
	mu    sync.Mutex
	lines map[domain.ExtensionID][]StatusLine
}

func NewStatuses() *Statuses {
	return &Statuses{lines: map[domain.ExtensionID][]StatusLine{}}
}

func (s *Statuses) Replace(
	_ context.Context,
	owner domain.ExtensionID,
	lines []StatusLine,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(lines) == 0 {
		delete(s.lines, owner)
		return nil
	}
	s.lines[owner] = slices.Clone(lines)
	return nil
}

func (s *Statuses) Lines(
	owner domain.ExtensionID,
) (
	lines []StatusLine,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.lines[owner])
}
