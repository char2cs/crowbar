package merge_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge"
)

type refusalCase struct {
	name    string
	setup   func(f *fixture)
	message string
}

func (tc refusalCase) run(t *testing.T) {
	f := newFixture(t)
	tc.setup(f)
	_, err := f.service.Merge(merge.Request{
		Strategy:    merge.StrategySquash,
		ParentPath:  f.parent(),
		ChildPath:   f.child,
		ChildBranch: featBranch,
		Subject:     squashSubject,
	})
	if !sameError(err, merge.ErrDirtyTree) {
		t.Fatalf("err = %v, want %v", err, merge.ErrDirtyTree)
	}
	if !strings.Contains(err.Error(), tc.message) {
		t.Fatalf("err = %q, want it to contain %q", err, tc.message)
	}
	if f.exists(f.parent(), "b.txt") {
		t.Fatal("a refused squash still merged")
	}
}

func stageInParent(f *fixture) {
	childWork(f)
	f.write(f.parent(), "a.txt", "staged\n")
	f.in(f.parent(), "add", "a.txt")
}

func leavePendingSquash(f *fixture) {
	childWork(f)
	f.write(f.parent(), ".git/SQUASH_MSG", "pending\n")
}

func unbornParent(f *fixture) {
	childWork(f)
	f.in(f.parent(), "checkout", "-q", "--orphan", "unborn")
	f.in(f.parent(), "rm", "-rfq", ".")
}

func TestSquashRefusesAnUnsettledParent(t *testing.T) {
	cases := []refusalCase{
		{name: "staged changes", setup: stageInParent, message: "staged changes"},
		{name: "pending squash message", setup: leavePendingSquash, message: "squash merge pending"},
		{name: "unborn branch", setup: unbornParent, message: "no commits yet"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
