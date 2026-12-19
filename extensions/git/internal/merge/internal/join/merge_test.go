package join_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fake/check"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fake/fixture"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/plan"
)

type mergeCase struct {
	Name     string
	strategy plan.Strategy
	setup    func(f fixture.Fixture)
	pending  bool
	WantErr  error
	verify   func(
		t *testing.T,
		f fixture.Fixture,
	)
}

func (tc mergeCase) Run(t *testing.T) {
	f := fixture.New(t, fake.NewRepo(t))
	if tc.setup != nil {
		tc.setup(f)
	}
	outcome, err := f.Service().Merge(plan.Request{
		Strategy:     tc.strategy,
		ParentPath:   f.Parent(),
		ParentBranch: fixture.MainBranch,
		ChildPath:    f.Child(),
		ChildBranch:  fixture.FeatBranch,
		Subject:      fixture.SquashSubject,
	})
	if !check.SameError(err, tc.WantErr) {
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
	f fixture.Fixture,
	outcome plan.Outcome,
) {
	t.Helper()
	if tip := f.In(f.Parent(), "rev-parse", "HEAD"); outcome.ParentTip != tip {
		t.Fatalf("parent tip = %q, want %q", outcome.ParentTip, tip)
	}
}

func diverge(f fixture.Fixture) {
	f.Commit(f.Parent(), "a.txt", "parent edit\n")
	f.Commit(f.Child(), "a.txt", "child edit\n")
}

func requireParentClean(
	t *testing.T,
	f fixture.Fixture,
) {
	t.Helper()
	f.RequireClean(f.Parent())
}

func TestMergeDefaultsToAMergeCommit(t *testing.T) {
	tc := mergeCase{
		Name:     "unknown strategy",
		strategy: plan.Strategy("other"),
		setup:    fixture.ChildWork,
		verify:   requireMergeCommit,
	}
	tc.Run(t)
}
