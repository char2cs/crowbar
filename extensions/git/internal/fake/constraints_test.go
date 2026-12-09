package fake_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func TestConstraints(t *testing.T) {
	target := fake.Target{Kind: fake.TargetFolder, ID: "f1"}
	rule := fake.Constraint{On: "move", Effect: "deny", Reason: "locked"}
	cases := []struct {
		name string
		act  func(constraints *fake.Constraints)
		want []fake.Constraint
	}{
		{
			name: "set stores the rules",
			act:  func(c *fake.Constraints) { _ = c.Set(target, []fake.Constraint{rule}) },
			want: []fake.Constraint{rule},
		},
		{
			name: "set replaces the rules",
			act: func(c *fake.Constraints) {
				_ = c.Set(target, []fake.Constraint{rule})
				_ = c.Set(target, nil)
			},
		},
		{
			name: "clear drops the rules",
			act: func(c *fake.Constraints) {
				_ = c.Set(target, []fake.Constraint{rule})
				_ = c.Clear(target)
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			constraints := fake.NewConstraints(fake.NewFaults())
			tc.act(constraints)
			requireEqual(t, constraints.Rules(target), tc.want)
		})
	}
}

func TestConstraintsInjectedFaults(t *testing.T) {
	faults := fake.NewFaults()
	constraints := fake.NewConstraints(faults)
	target := fake.Target{Kind: fake.TargetFile, ID: "f1", Path: "a"}
	faults.Inject(fake.CallConstraintsSet, fake.NewError(fake.KindInvalid, "bad"), 1)
	faults.Inject(fake.CallConstraintsClear, fake.NewError(fake.KindInvalid, "bad"), 1)
	requireKind(t, constraints.Set(target, nil), fake.KindInvalid)
	requireKind(t, constraints.Clear(target), fake.KindInvalid)
}
