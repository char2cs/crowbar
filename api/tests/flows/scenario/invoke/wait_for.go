package invoke

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

var (
	ErrNoDeadline    = errors.New("scenario: wait-for needs a positive deadline")
	ErrBadCount      = errors.New("scenario: wait-for exactly needs a positive count and an until event")
	ErrUntilNeedsEnd = errors.New("scenario: wait-for until-match needs an until event")
)

type WaitFor struct {
	Event      string         `yaml:"event"`
	Scope      string         `yaml:"scope"`
	Deadline   time.Duration  `yaml:"deadline"`
	Match      map[string]any `yaml:"match"`
	Until      string         `yaml:"until"`
	UntilMatch map[string]any `yaml:"until-match"`
	Exactly    int            `yaml:"exactly"`
}

func (w *WaitFor) Validate() error {
	if err := kind.RequireText("event", w.Event); err != nil {
		return err
	}
	if w.Deadline <= 0 {
		return fmt.Errorf("validate wait-for %q: %w", w.Event, ErrNoDeadline)
	}
	negativeCount := w.Exactly < 0
	countWithoutEnd := w.Exactly > 0 && w.Until == ""
	if negativeCount || countWithoutEnd {
		return fmt.Errorf("validate wait-for %q: %w", w.Event, ErrBadCount)
	}
	if len(w.UntilMatch) > 0 && w.Until == "" {
		return fmt.Errorf("validate wait-for %q: %w", w.Event, ErrUntilNeedsEnd)
	}
	for _, match := range []map[string]any{w.Match, w.UntilMatch} {
		if pointer, bad := firstBadPointer(match); bad {
			return fmt.Errorf("validate wait-for %q: match %q: %w", w.Event, pointer, kind.ErrBadPointer)
		}
	}
	return nil
}

func firstBadPointer(
	match map[string]any,
) (
	pointer string,
	bad bool,
) {
	for pointer = range match {
		if !strings.HasPrefix(pointer, kind.PointerPrefix) {
			return pointer, true
		}
	}
	return "", false
}
