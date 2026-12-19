package join_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fixture/joinfix"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
)

type mergeCase struct {
	Name     string
	strategy plan.Strategy
	setup    func(f *rootfix.Fixture)
	pending  bool
	WantErr  error
	verify   func(
		t *testing.T,
		f *rootfix.Fixture,
	)
}

func (tc mergeCase) Run(t *testing.T) {
	f := rootfix.NewFixture(t)
	if tc.setup != nil {
		tc.setup(f)
	}
	outcome, err := f.Service.Merge(plan.Request{
		Strategy:     tc.strategy,
		ParentPath:   f.Parent(),
		ParentBranch: rootfix.MainBranch,
		ChildPath:    f.Child,
		ChildBranch:  rootfix.FeatBranch,
		Subject:      joinfix.SquashSubject,
	})
	if !rootfix.SameError(err, tc.WantErr) {
		t.Fatalf("err = %v, want %v", err, tc.WantErr)
	}
	if outcome.ConflictsPending != tc.pending {
		t.Fatalf("conflicts pending = %v, want %v", outcome.ConflictsPending, tc.pending)
	}
	if tc.WantErr == nil && !tc.pending {
		requireParentTip(t, f, outcome)
	}
	if tc.verify != nil {
		tc.verify(t, f)
	}
}

func requireParentTip(
	t *testing.T,
	f *rootfix.Fixture,
	outcome plan.Outcome,
) {
	t.Helper()
	if tip := f.In(f.Parent(), "rev-parse", "HEAD"); outcome.ParentTip != tip {
		t.Fatalf("parent tip = %q, want %q", outcome.ParentTip, tip)
	}
}

func diverge(f *rootfix.Fixture) {
	f.Commit(f.Parent(), "a.txt", "parent edit\n")
	f.Commit(f.Child, "a.txt", "child edit\n")
}

func requireParentClean(
	t *testing.T,
	f *rootfix.Fixture,
) {
	t.Helper()
	f.RequireClean(f.Parent())
}

func TestMergeDefaultsToAMergeCommit(t *testing.T) {
	tc := mergeCase{
		Name:     "unknown strategy",
		strategy: plan.Strategy("other"),
		setup:    joinfix.ChildWork,
		verify:   requireMergeCommit,
	}
	tc.Run(t)
}
