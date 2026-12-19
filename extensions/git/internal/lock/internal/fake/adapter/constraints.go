package adapter

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/constraint"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/rule"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/veto"
)

type constraints struct {
	constraints *constraint.Constraints
}

func NewConstraints(host *constraint.Constraints) rule.Constraints {
	return constraints{constraints: host}
}

func (a constraints) Set(
	folder string,
	rules []rule.Rule,
) error {
	var pushed []constraint.Constraint
	for _, item := range rules {
		pushed = append(pushed, hostRule(item))
	}
	err := a.constraints.Set(FolderTarget(folder), pushed)
	var failure fault.Error
	if !errors.As(err, &failure) || failure.Kind != fault.KindDeniedRefused {
		return err
	}
	return veto.ConstraintRefusedError{Reason: failure.Message}
}

func hostRule(item rule.Rule) (pushed constraint.Constraint) {
	pushed = constraint.Constraint{On: string(item.On), Effect: string(item.Effect), Reason: item.Reason}
	if item.Then != "" {
		then := item.Then
		pushed.Then = &then
	}
	return pushed
}
