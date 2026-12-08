package scenario

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrNoDeadline = errors.New("scenario: wait-for needs a positive deadline")

type WaitFor struct {
	Event    string         `yaml:"event"`
	Scope    string         `yaml:"scope"`
	Deadline time.Duration  `yaml:"deadline"`
	Match    map[string]any `yaml:"match"`
}

func (w *WaitFor) Validate() error {
	if err := requireText("event", w.Event); err != nil {
		return err
	}
	if w.Deadline <= 0 {
		return fmt.Errorf("validate wait-for %q: %w", w.Event, ErrNoDeadline)
	}
	for pointer := range w.Match {
		if !strings.HasPrefix(pointer, pointerPrefix) {
			return fmt.Errorf("validate wait-for %q: match %q: %w", w.Event, pointer, ErrBadPointer)
		}
	}
	return nil
}
