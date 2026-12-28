package logstatus

import (
	"context"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/signal"
)

type statuses struct {
	signals signal.Sender
	mu      sync.Mutex
	lines   map[extension.ID][]Line
	facts   map[extension.ID]Facts
}

func New(
	signals signal.Sender,
) Book {
	return &statuses{
		signals: signals,
		lines:   map[extension.ID][]Line{},
		facts:   map[extension.ID]Facts{},
	}
}

func (s *statuses) Replace(
	_ context.Context,
	owner extension.ID,
	lines []Line,
) error {
	if s.keep(owner, lines) {
		s.announce(owner)
	}
	return nil
}

func (s *statuses) ReplaceFacts(
	_ context.Context,
	owner extension.ID,
	facts Facts,
) error {
	if s.keepFacts(owner, facts) {
		s.announce(owner)
	}
	return nil
}

func (s *statuses) Clear(
	_ context.Context,
	owner extension.ID,
) error {
	lines := s.keep(owner, nil)
	facts := s.keepFacts(owner, Facts{})
	if lines || facts {
		s.announce(owner)
	}
	return nil
}

func (s *statuses) announce(
	owner extension.ID,
) {
	s.signals.Signal(event.Signal{Name: event.ExtensionChanged, Target: owner.String()})
}

func (s *statuses) keep(
	owner extension.ID,
	lines []Line,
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

func (s *statuses) Lines(
	owner extension.ID,
) (
	lines []Line,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.lines[owner])
}

func (s *statuses) keepFacts(
	owner extension.ID,
	facts Facts,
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

func (s *statuses) Facts(
	owner extension.ID,
) Facts {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.facts[owner].clone()
}
