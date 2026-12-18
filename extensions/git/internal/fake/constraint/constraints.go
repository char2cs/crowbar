package constraint

import (
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
)

type Constraints struct {
	faults *fault.Faults
	stored map[view.Target][]Constraint
}

func NewConstraints(faults *fault.Faults) *Constraints {
	return &Constraints{faults: faults, stored: map[view.Target][]Constraint{}}
}

func (c *Constraints) Set(
	target view.Target,
	rules []Constraint,
) error {
	if err := c.faults.Trip(fault.CallConstraintsSet); err != nil {
		return err
	}
	c.stored[target] = slices.Clone(rules)
	return nil
}

func (c *Constraints) Clear(target view.Target) error {
	if err := c.faults.Trip(fault.CallConstraintsClear); err != nil {
		return err
	}
	delete(c.stored, target)
	return nil
}

func (c *Constraints) Rules(target view.Target) []Constraint {
	return slices.Clone(c.stored[target])
}
