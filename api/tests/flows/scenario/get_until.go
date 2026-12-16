package scenario

import (
	"errors"
	"fmt"
	"time"
)

var ErrNoCondition = errors.New("scenario: get-until needs expect or contains to wait for")

type GetUntil struct {
	Call     `yaml:",inline"`
	Deadline time.Duration `yaml:"deadline"`
}

func (g *GetUntil) Validate() error {
	if err := g.Call.Validate(); err != nil {
		return err
	}
	if g.Deadline <= 0 {
		return fmt.Errorf("validate get-until %q: %w", g.Action, ErrNoDeadline)
	}
	if len(g.baseExpect()) == 0 && len(g.Contains) == 0 && len(g.Ordered) == 0 {
		return fmt.Errorf("validate get-until %q: %w", g.Action, ErrNoCondition)
	}
	return nil
}
