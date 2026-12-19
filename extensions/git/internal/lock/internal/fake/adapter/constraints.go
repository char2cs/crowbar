package adapter

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/rule"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/veto"
)

type constraints struct {
	constraints *fake.Constraints
}

func NewConstraints(host *fake.Constraints) rule.Constraints {
	return constraints{constraints: host}
}

func (a constraints) Set(
	folder string,
	rules []rule.Rule,
) error {
	var pushed []fake.Constraint
	for _, item := range rules {
		pushed = append(pushed, hostRule(item))
	}
	err := a.constraints.Set(FolderTarget(folder), pushed)
	var failure fake.Error
	if !errors.As(err, &failure) || failure.Kind != fake.KindDeniedRefused {
		return err
	}
	return veto.ConstraintRefusedError{Reason: failure.Message}
}

func hostRule(item rule.Rule) (pushed fake.Constraint) {
	pushed = fake.Constraint{On: string(item.On), Effect: string(item.Effect), Reason: item.Reason}
	if item.Then != "" {
		then := item.Then
		pushed.Then = &then
	}
	return pushed
}
