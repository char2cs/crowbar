package loghost

import (
	"context"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/signal"
)

type logStatuses struct {
	signals signal.Sender
	mu      sync.Mutex
	lines   map[extension.ID][]LogStatusLine
}

func NewLogStatuses(
	signals signal.Sender,
) LogStatusBook {
	return &logStatuses{signals: signals, lines: map[extension.ID][]LogStatusLine{}}
}

func (s *logStatuses) Replace(
	_ context.Context,
	owner extension.ID,
	lines []LogStatusLine,
) error {
	if s.keep(owner, lines) {
		s.signals.Signal(event.Signal{Name: event.ExtensionChanged, Target: owner.String()})
	}
	return nil
}

func (s *logStatuses) keep(
	owner extension.ID,
	lines []LogStatusLine,
) (
	changed bool,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if slices.Equal(s.lines[owner], lines) {
		return false
	}
	if len(lines) == 0 {
		delete(s.lines, owner)
		return true
	}
	s.lines[owner] = slices.Clone(lines)
	return true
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
