package gesture

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

var (
	ErrUnknownState     = errors.New("scenario: unknown element state")
	ErrNegativeDeadline = errors.New("scenario: shell check deadline is negative")
	ErrNegativeCount    = errors.New("scenario: shell check count is negative")
)

const (
	StateSelected = "selected"
	StateDisabled = "disabled"
	StateExpanded = "expanded"
	StateBusy     = "busy"
)

type ShellCheck struct {
	ID       string        `yaml:"id"`
	Text     string        `yaml:"text"`
	State    string        `yaml:"state"`
	Present  *bool         `yaml:"present"`
	Count    int           `yaml:"count"`
	Deadline time.Duration `yaml:"deadline"`
}

func elementStates() []string {
	return []string{StateSelected, StateDisabled, StateExpanded, StateBusy}
}

func (s *ShellCheck) Validate() error {
	if err := kind.RequireText("id", s.ID); err != nil {
		return err
	}
	if s.Deadline < 0 {
		return fmt.Errorf("validate shell deadline: %v: %w", s.Deadline, ErrNegativeDeadline)
	}
	if s.Count < 0 {
		return fmt.Errorf("validate shell count: %d: %w", s.Count, ErrNegativeCount)
	}
	if s.State == "" || slices.Contains(elementStates(), s.State) {
		return nil
	}
	return fmt.Errorf("validate shell state: %q, allowed %v: %w", s.State, elementStates(), ErrUnknownState)
}

func (s *ShellCheck) Expected() bool {
	return s.Present == nil || *s.Present
}
