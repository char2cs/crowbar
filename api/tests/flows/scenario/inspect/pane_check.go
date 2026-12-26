package inspect

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/gesture"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

var ErrNoPaneExpect = errors.New("scenario: pane.check needs expect pointers to compare")

type PaneCheck struct {
	Label    string         `yaml:"label"`
	Script   string         `yaml:"script"`
	Expect   map[string]any `yaml:"expect"`
	Deadline time.Duration  `yaml:"deadline"`
}

func (p *PaneCheck) Validate() error {
	if err := kind.RequireText("label", p.Label); err != nil {
		return err
	}
	if err := kind.RequireText("script", p.Script); err != nil {
		return err
	}
	if p.Deadline < 0 {
		return fmt.Errorf("validate pane.check %q: %v: %w", p.Label, p.Deadline, gesture.ErrNegativeDeadline)
	}
	if len(p.Expect) == 0 {
		return fmt.Errorf("validate pane.check %q: %w", p.Label, ErrNoPaneExpect)
	}
	for pointer := range p.Expect {
		if !strings.HasPrefix(pointer, kind.PointerPrefix) {
			return fmt.Errorf("validate pane.check %q: pointer %q: %w", p.Label, pointer, kind.ErrBadPointer)
		}
	}
	return nil
}
