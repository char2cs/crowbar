package fault_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fake/check"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fake/fixture"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/plan"
)

type refusalCase struct {
	Name    string
	setup   func(f fixture.Fixture)
	message string
}

func (tc refusalCase) Run(t *testing.T) {
	f := fixture.New(t, fake.NewRepo(t))
	tc.setup(f)
	_, err := f.Service().Merge(plan.Request{
		Strategy:    plan.StrategySquash,
		ParentPath:  f.Parent(),
		ChildPath:   f.Child(),
		ChildBranch: fixture.FeatBranch,
		Subject:     fixture.SquashSubject,
	})
	if !check.SameError(err, fault.ErrDirtyTree) {
		t.Fatalf("err = %v, want %v", err, fault.ErrDirtyTree)
	}
	if !strings.Contains(err.Error(), tc.message) {
		t.Fatalf("err = %q, want it to contain %q", err, tc.message)
	}
	if f.Exists(f.Parent(), "b.txt") {
		t.Fatal("a refused squash still merged")
	}
}

func stageInParent(f fixture.Fixture) {
	fixture.ChildWork(f)
	f.Write(f.Parent(), "a.txt", "staged\n")
	f.In(f.Parent(), "add", "a.txt")
}

func leavePendingSquash(f fixture.Fixture) {
	fixture.ChildWork(f)
	f.Write(f.Parent(), ".git/SQUASH_MSG", "pending\n")
}

func unbornParent(f fixture.Fixture) {
	fixture.ChildWork(f)
	f.In(f.Parent(), "checkout", "-q", "--orphan", "unborn")
	f.In(f.Parent(), "rm", "-rfq", ".")
}

func TestSquashRefusesAnUnsettledParent(t *testing.T) {
	cases := []refusalCase{
		{Name: "staged changes", setup: stageInParent, message: "staged changes"},
		{Name: "pending squash message", setup: leavePendingSquash, message: "squash merge pending"},
		{Name: "unborn branch", setup: unbornParent, message: "no commits yet"},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Run)
	}
}
