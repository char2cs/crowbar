package lockhost

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/constraint"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/rule"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

type constraints struct {
	constraints *constraint.Fake
}

func NewConstraints(host *constraint.Fake) rule.Constraints {
	return constraints{constraints: host}
}

func (a constraints) Set(
	listed string,
	rules []rule.Rule,
) error {
	var pushed []constraint.Constraint
	for _, item := range rules {
		pushed = append(pushed, hostRule(item))
	}
	err := a.constraints.Set(FolderTarget(listed), pushed)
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

func ReparentRule() constraint.Constraint {
	then := "git.reparent"
	return constraint.Constraint{On: "move", Effect: "run", Then: &then}
}

func DenyRule() constraint.Constraint {
	return constraint.Constraint{On: "file-write", Effect: "deny", Reason: "Read-only: this branch is locked"}
}
