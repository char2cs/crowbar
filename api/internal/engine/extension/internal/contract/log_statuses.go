package contract

import (
	"context"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type LogStatuses struct {
	mu    sync.Mutex
	lines map[domain.ExtensionID][]LogStatusLine
}

func NewLogStatuses() *LogStatuses {
	return &LogStatuses{lines: map[domain.ExtensionID][]LogStatusLine{}}
}

func (s *LogStatuses) Replace(
	_ context.Context,
	owner domain.ExtensionID,
	lines []LogStatusLine,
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

func (s *LogStatuses) Lines(
	owner domain.ExtensionID,
) (
	lines []LogStatusLine,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.lines[owner])
}
