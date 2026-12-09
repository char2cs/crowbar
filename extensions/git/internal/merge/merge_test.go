package merge_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge"
)

const squashSubject = "Squash merge feat"

type mergeCase struct {
	name     string
	strategy merge.Strategy
	setup    func(f *fixture)
	pending  bool
	wantErr  error
	verify   func(
		t *testing.T,
		f *fixture,
	)
}

func (tc mergeCase) run(t *testing.T) {
	f := newFixture(t)
	if tc.setup != nil {
		tc.setup(f)
	}
	outcome, err := f.service.Merge(merge.Request{
		Strategy:     tc.strategy,
		ParentPath:   f.parent(),
		ParentBranch: mainBranch,
		ChildPath:    f.child,
		ChildBranch:  featBranch,
		Subject:      squashSubject,
	})
	if !sameError(err, tc.wantErr) {
		t.Fatalf("err = %v, want %v", err, tc.wantErr)
	}
	if outcome.ConflictsPending != tc.pending {
		t.Fatalf("conflicts pending = %v, want %v", outcome.ConflictsPending, tc.pending)
	}
	if tc.wantErr == nil && !tc.pending {
		requireParentTip(t, f, outcome)
	}
	if tc.verify != nil {
		tc.verify(t, f)
	}
}

func requireParentTip(
	t *testing.T,
	f *fixture,
	outcome merge.Outcome,
) {
	t.Helper()
	if tip := f.in(f.parent(), "rev-parse", "HEAD"); outcome.ParentTip != tip {
		t.Fatalf("parent tip = %q, want %q", outcome.ParentTip, tip)
	}
}

func childWork(f *fixture) {
	f.commit(f.child, "b.txt", "b\n")
}

func diverge(f *fixture) {
	f.commit(f.parent(), "a.txt", "parent edit\n")
	f.commit(f.child, "a.txt", "child edit\n")
}

func requireParentClean(
	t *testing.T,
	f *fixture,
) {
	t.Helper()
	f.requireClean(f.parent())
}

func TestMergeDefaultsToAMergeCommit(t *testing.T) {
	tc := mergeCase{
		name:     "unknown strategy",
		strategy: merge.Strategy("other"),
		setup:    childWork,
		verify:   requireMergeCommit,
	}
	tc.run(t)
}
