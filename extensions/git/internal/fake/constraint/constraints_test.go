package constraint_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/constraint"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
)

func TestConstraints(t *testing.T) {
	target := view.Target{Kind: view.TargetFolder, ID: "f1"}
	rule := constraint.Constraint{On: "move", Effect: "deny", Reason: "locked"}
	cases := []struct {
		name string
		act  func(constraints *constraint.Constraints)
		want []constraint.Constraint
	}{
		{
			name: "set stores the rules",
			act:  func(c *constraint.Constraints) { _ = c.Set(target, []constraint.Constraint{rule}) },
			want: []constraint.Constraint{rule},
		},
		{
			name: "set replaces the rules",
			act: func(c *constraint.Constraints) {
				_ = c.Set(target, []constraint.Constraint{rule})
				_ = c.Set(target, nil)
			},
		},
		{
			name: "clear drops the rules",
			act: func(c *constraint.Constraints) {
				_ = c.Set(target, []constraint.Constraint{rule})
				_ = c.Clear(target)
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			constraints := constraint.NewConstraints(fault.NewFaults())
			tc.act(constraints)
			expect.Equal(t, constraints.Rules(target), tc.want)
		})
	}
}

func TestConstraintsInjectedFaults(t *testing.T) {
	faults := fault.NewFaults()
	constraints := constraint.NewConstraints(faults)
	target := view.Target{Kind: view.TargetFile, ID: "f1", Path: "a"}
	faults.Inject(fault.CallConstraintsSet, fault.NewError(fault.KindInvalid, "bad"), 1)
	faults.Inject(fault.CallConstraintsClear, fault.NewError(fault.KindInvalid, "bad"), 1)
	expect.Kind(t, constraints.Set(target, nil), fault.KindInvalid)
	expect.Kind(t, constraints.Clear(target), fault.KindInvalid)
}
