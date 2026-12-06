package scenario

import (
	"errors"
	"fmt"
	"time"
)

var ErrNoDeadline = errors.New("scenario: wait-for needs a positive deadline")

type WaitFor struct {
	Event    string        `yaml:"event"`
	Deadline time.Duration `yaml:"deadline"`
}

func (w *WaitFor) Validate() error {
	if err := requireText("event", w.Event); err != nil {
		return err
	}
	if w.Deadline <= 0 {
		return fmt.Errorf("validate wait-for %q: %w", w.Event, ErrNoDeadline)
	}
	return nil
}
