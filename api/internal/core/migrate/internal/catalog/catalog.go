package catalog

import (
	"cmp"
	"slices"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/step"
)

type Catalog struct {
	steps []step.Step
	known int
}

func New(
	steps ...step.Step,
) (
	*Catalog,
	error,
) {
	sorted := slices.Clone(steps)
	slices.SortStableFunc(sorted, func(
		a step.Step,
		b step.Step,
	) int {
		return cmp.Compare(a.Number, b.Number)
	})
	if err := checkSteps(sorted); err != nil {
		return nil, err
	}
	known, err := bumpChain(sorted)
	if err != nil {
		return nil, err
	}
	if err := checkPlacement(sorted, known); err != nil {
		return nil, err
	}
	return &Catalog{steps: sorted, known: known}, nil
}

func (c *Catalog) Known() int {
	return c.known
}

func (c *Catalog) Has(
	number int,
) bool {
	_, ok := c.Step(number)
	return ok
}

func (c *Catalog) Step(
	number int,
) (
	step.Step,
	bool,
) {
	i := slices.IndexFunc(c.steps, func(s step.Step) bool { return s.Number == number })
	if i < 0 {
		return step.Step{}, false
	}
	return c.steps[i], true
}

func (c *Catalog) Order(
	layout int,
	applied func(step.Step) bool,
) (
	out []step.Step,
) {
	for at := layout; at <= c.known; at++ {
		out = c.appendPreOpen(out, at, applied)
	}
	for _, s := range c.steps {
		if s.Phase == step.PostOpen && !applied(s) {
			out = append(out, s)
		}
	}
	return out
}

func (c *Catalog) appendPreOpen(
	out []step.Step,
	layout int,
	applied func(step.Step) bool,
) []step.Step {
	var bump []step.Step
	for _, s := range c.steps {
		if s.Phase != step.PreOpen || s.From != layout {
			continue
		}
		switch {
		case s.Bumps():
			bump = append(bump, s)
		case !applied(s):
			out = append(out, s)
		}
	}
	return append(out, bump...)
}
