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
	facts   map[extension.ID]LogFacts
}

func NewLogStatuses(
	signals signal.Sender,
) LogStatusBook {
	return &logStatuses{
		signals: signals,
		lines:   map[extension.ID][]LogStatusLine{},
		facts:   map[extension.ID]LogFacts{},
	}
}

func (s *logStatuses) Replace(
	_ context.Context,
	owner extension.ID,
	lines []LogStatusLine,
) error {
	s.announce(owner, s.keep(owner, lines))
	return nil
}

func (s *logStatuses) ReplaceFacts(
	_ context.Context,
	owner extension.ID,
	facts LogFacts,
) error {
	s.announce(owner, s.keepFacts(owner, facts))
	return nil
}

func (s *logStatuses) Clear(
	_ context.Context,
	owner extension.ID,
) error {
	lines := s.keep(owner, nil)
	facts := s.keepFacts(owner, LogFacts{})
	s.announce(owner, lines || facts)
	return nil
}

func (s *logStatuses) announce(
	owner extension.ID,
	changed bool,
) {
	if changed {
		s.signals.Signal(event.Signal{Name: event.ExtensionChanged, Target: owner.String()})
	}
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

func (s *logStatuses) keepFacts(
	owner extension.ID,
	facts LogFacts,
) (
	changed bool,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.facts[owner].equal(facts) {
		return false
	}
	if len(facts.Rows) == 0 {
		delete(s.facts, owner)
		return true
	}
	s.facts[owner] = facts.clone()
	return true
}

func (s *logStatuses) Facts(
	owner extension.ID,
) LogFacts {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.facts[owner].clone()
}
