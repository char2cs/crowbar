package scenario

import (
	"errors"
	"fmt"
	"slices"
)

var ErrUnknownState = errors.New("scenario: unknown element state")

const (
	StateSelected = "selected"
	StateDisabled = "disabled"
	StateExpanded = "expanded"
	StateBusy     = "busy"
)

type ShellCheck struct {
	ID      string `yaml:"id"`
	Text    string `yaml:"text"`
	State   string `yaml:"state"`
	Present *bool  `yaml:"present"`
}

func elementStates() []string {
	return []string{StateSelected, StateDisabled, StateExpanded, StateBusy}
}

func (s *ShellCheck) Validate() error {
	if err := requireText("id", s.ID); err != nil {
		return err
	}
	if s.State == "" || slices.Contains(elementStates(), s.State) {
		return nil
	}
	return fmt.Errorf("validate shell state: %q, allowed %v: %w", s.State, elementStates(), ErrUnknownState)
}

func (s *ShellCheck) Expected() bool {
	return s.Present == nil || *s.Present
}
