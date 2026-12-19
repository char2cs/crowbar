package fault_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fixture/joinfix"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
)

type refusalCase struct {
	Name    string
	setup   func(f *rootfix.Fixture)
	message string
}

func (tc refusalCase) Run(t *testing.T) {
	f := rootfix.NewFixture(t)
	tc.setup(f)
	_, err := f.Service.Merge(plan.Request{
		Strategy:    plan.StrategySquash,
		ParentPath:  f.Parent(),
		ChildPath:   f.Child,
		ChildBranch: rootfix.FeatBranch,
		Subject:     joinfix.SquashSubject,
	})
	if !rootfix.SameError(err, fault.ErrDirtyTree) {
		t.Fatalf("err = %v, want %v", err, fault.ErrDirtyTree)
	}
	if !strings.Contains(err.Error(), tc.message) {
		t.Fatalf("err = %q, want it to contain %q", err, tc.message)
	}
	if f.Exists(f.Parent(), "b.txt") {
		t.Fatal("a refused squash still merged")
	}
}

func stageInParent(f *rootfix.Fixture) {
	joinfix.ChildWork(f)
	f.Write(f.Parent(), "a.txt", "staged\n")
	f.In(f.Parent(), "add", "a.txt")
}

func leavePendingSquash(f *rootfix.Fixture) {
	joinfix.ChildWork(f)
	f.Write(f.Parent(), ".git/SQUASH_MSG", "pending\n")
}

func unbornParent(f *rootfix.Fixture) {
	joinfix.ChildWork(f)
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
