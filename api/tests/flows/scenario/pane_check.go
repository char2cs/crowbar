package scenario

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrNoPaneExpect = errors.New("scenario: pane.check needs expect pointers to compare")

type PaneCheck struct {
	Label    string         `yaml:"label"`
	Script   string         `yaml:"script"`
	Expect   map[string]any `yaml:"expect"`
	Deadline time.Duration  `yaml:"deadline"`
}

func (p *PaneCheck) Validate() error {
	if err := requireText("label", p.Label); err != nil {
		return err
	}
	if err := requireText("script", p.Script); err != nil {
		return err
	}
	if p.Deadline < 0 {
		return fmt.Errorf("validate pane.check %q: %v: %w", p.Label, p.Deadline, ErrNegativeDeadline)
	}
	if len(p.Expect) == 0 {
		return fmt.Errorf("validate pane.check %q: %w", p.Label, ErrNoPaneExpect)
	}
	for pointer := range p.Expect {
		if !strings.HasPrefix(pointer, pointerPrefix) {
			return fmt.Errorf("validate pane.check %q: pointer %q: %w", p.Label, pointer, ErrBadPointer)
		}
	}
	return nil
}
