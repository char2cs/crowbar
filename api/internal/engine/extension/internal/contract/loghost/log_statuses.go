package loghost

import (
	"context"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type logStatuses struct {
	mu    sync.Mutex
	lines map[extension.ID][]LogStatusLine
}

func NewLogStatuses() LogStatusBook {
	return &logStatuses{lines: map[extension.ID][]LogStatusLine{}}
}

func (s *logStatuses) Replace(
	_ context.Context,
	owner extension.ID,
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

func (s *logStatuses) Lines(
	owner extension.ID,
) (
	lines []LogStatusLine,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.lines[owner])
}
