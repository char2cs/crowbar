package loghost

import (
	"context"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Statuses interface {
	Replace(
		_ context.Context,
		owner domain.ExtensionID,
		lines []StatusLine,
	) error
	Lines(
		owner domain.ExtensionID,
	) (
		lines []StatusLine,
	)
}
type statuses struct {
	mu    sync.Mutex
	lines map[domain.ExtensionID][]StatusLine
}

func NewStatuses() *statuses {
	return &statuses{lines: map[domain.ExtensionID][]StatusLine{}}
}

func (s *statuses) Replace(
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

func (s *statuses) Lines(
	owner domain.ExtensionID,
) (
	lines []StatusLine,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.lines[owner])
}
