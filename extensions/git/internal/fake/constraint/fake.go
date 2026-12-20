package constraint

import (
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
)

type Fake struct {
	faults *fault.Fake
	stored map[view.Target][]Constraint
}

func NewConstraints(faults *fault.Fake) *Fake {
	return &Fake{faults: faults, stored: map[view.Target][]Constraint{}}
}

func (c *Fake) Set(
	target view.Target,
	rules []Constraint,
) error {
	if err := c.faults.Trip(fault.CallConstraintsSet); err != nil {
		return err
	}
	c.stored[target] = slices.Clone(rules)
	return nil
}

func (c *Fake) Clear(target view.Target) error {
	if err := c.faults.Trip(fault.CallConstraintsClear); err != nil {
		return err
	}
	delete(c.stored, target)
	return nil
}

func (c *Fake) Rules(target view.Target) []Constraint {
	return slices.Clone(c.stored[target])
}
