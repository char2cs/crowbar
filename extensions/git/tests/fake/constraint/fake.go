package constraint

import (
	"errors"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"go.bytecodealliance.org/cm"

	witconstraints "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/constraints"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	hostconstraint "github.com/char2cs/crowbar/extensions/git/internal/host/constraint"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/view"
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

func encodeFault(err error) types.Error {
	var failure fault.Error
	if !errors.As(err, &failure) {
		return types.ErrorFailed(err.Error())
	}
	if failure.Kind == fault.KindDeniedRefused {
		return types.ErrorDenied(types.DenialRefused(failure.Message))
	}
	if failure.Kind == fault.KindFull {
		return types.ErrorFull()
	}
	return types.ErrorFailed(failure.Message)
}

func settled(err error) cm.Result[witconstraints.Error, struct{}, witconstraints.Error] {
	if err == nil {
		return cm.OK[cm.Result[witconstraints.Error, struct{}, witconstraints.Error]](struct{}{})
	}
	return cm.Err[cm.Result[witconstraints.Error, struct{}, witconstraints.Error]](encodeFault(err))
}

func targetOf(target witconstraints.Target) view.Target {
	if folder := target.Folder(); folder != nil {
		return view.Target{Kind: view.TargetFolder, ID: *folder}
	}
	return view.Target{}
}

func fakeRulesOf(rules []witconstraints.Constraint) (mapped []Constraint) {
	for _, rule := range rules {
		mapped = append(mapped, Constraint{On: rule.On.String(), Effect: rule.Effect.String(), Reason: rule.Reason, Then: rule.Then.Some()})
	}
	return mapped
}

func Table(source *Fake) hostconstraint.Imports {
	return hostconstraint.Imports{
		Release: handover.Free,
		Set: func(
			target witconstraints.Target,
			rules cm.List[witconstraints.Constraint],
		) cm.Result[witconstraints.Error, struct{}, witconstraints.Error] {
			return settled(source.Set(targetOf(target), fakeRulesOf(rules.Slice())))
		},
		Clear: func(target witconstraints.Target) cm.Result[witconstraints.Error, struct{}, witconstraints.Error] {
			return settled(source.Clear(targetOf(target)))
		},
	}
}
