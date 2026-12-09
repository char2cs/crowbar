package fake

import "slices"

type Constraints struct {
	faults *Faults
	stored map[Target][]Constraint
}

func NewConstraints(faults *Faults) *Constraints {
	return &Constraints{faults: faults, stored: map[Target][]Constraint{}}
}

func (c *Constraints) Set(
	target Target,
	rules []Constraint,
) error {
	if err := c.faults.Trip(CallConstraintsSet); err != nil {
		return err
	}
	c.stored[target] = slices.Clone(rules)
	return nil
}

func (c *Constraints) Clear(target Target) error {
	if err := c.faults.Trip(CallConstraintsClear); err != nil {
		return err
	}
	delete(c.stored, target)
	return nil
}

func (c *Constraints) Rules(target Target) []Constraint {
	return slices.Clone(c.stored[target])
}
