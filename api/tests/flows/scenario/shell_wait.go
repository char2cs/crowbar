package scenario

import (
	"errors"
	"fmt"
)

var ErrNoShellDeadline = errors.New("scenario: shell-wait needs a positive deadline")

type ShellWait struct {
	ShellCheck `yaml:",inline"`
}

func (s *ShellWait) Validate() error {
	if err := s.ShellCheck.Validate(); err != nil {
		return err
	}
	if s.Deadline <= 0 {
		return fmt.Errorf("validate shell-wait %q: %w", s.ID, ErrNoShellDeadline)
	}
	return nil
}
