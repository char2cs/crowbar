package gesture

import (
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

const (
	ButtonLeft  = "left"
	ButtonRight = "right"
	maxClicks   = 2
)

var (
	ErrUnknownButton = errors.New("scenario: unknown mouse button")
	ErrBadClickCount = errors.New("scenario: click count is 1 or 2")
)

type Click struct {
	Target string `yaml:"target"`
	Button string `yaml:"button"`
	Count  int    `yaml:"count"`
}

func buttons() []string {
	return []string{ButtonLeft, ButtonRight}
}

func (c *Click) Validate() error {
	if err := kind.RequireText("target", c.Target); err != nil {
		return err
	}
	if c.Button != "" && !slices.Contains(buttons(), c.Button) {
		return fmt.Errorf("validate click: %q, allowed %v: %w", c.Button, buttons(), ErrUnknownButton)
	}
	if c.Count < 0 || c.Count > maxClicks {
		return fmt.Errorf("validate click: %d: %w", c.Count, ErrBadClickCount)
	}
	return nil
}
