package join_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fake/check"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fake/fixture"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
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

func requireMergeCommit(
	t *testing.T,
	f fixture.Fixture,
) {
	t.Helper()
	if parents := strings.Fields(f.In(f.Parent(), "rev-list", "--parents", "-n1", "HEAD")); len(parents) != 3 {
		t.Fatalf("head is not a merge commit: %v", parents)
	}
	if !f.Exists(f.Parent(), "b.txt") {
		t.Fatal("b.txt missing from the parent")
	}
}

func detachParent(f fixture.Fixture) {
	f.In(f.Parent(), "checkout", "-q", "--detach")
	fixture.ChildWork(f)
}

func TestMergeCommit(t *testing.T) {
	cases := []mergeCase{
		{Name: "clean merge", strategy: plan.StrategyMerge, setup: fixture.ChildWork, verify: requireMergeCommit},
		{Name: "detached parent", strategy: plan.StrategyMerge, setup: detachParent, verify: requireMergeCommit},
		{Name: "conflict is aborted", strategy: plan.StrategyMerge, setup: diverge, pending: true, verify: requireParentClean},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Run)
	}
}

func divergeWithoutConflict(f fixture.Fixture) {
	f.Commit(f.Parent(), "c.txt", "c\n")
	f.Commit(f.Child(), "b.txt", "b\n")
}

func requireLinearHistory(
	t *testing.T,
	f fixture.Fixture,
) {
	t.Helper()
	if merges := f.In(f.Parent(), "rev-list", "--merges", "--count", "HEAD"); merges != "0" {
		t.Fatalf("merge commits = %s", merges)
	}
	if !f.Exists(f.Parent(), "b.txt") || !f.Exists(f.Parent(), "c.txt") {
		t.Fatal("parent lacks the rebased work")
	}
}

func requireChildAbortedClean(
	t *testing.T,
	f fixture.Fixture,
) {
	t.Helper()
	f.RequireClean(f.Child())
	if branch := f.In(f.Child(), "symbolic-ref", "--short", "HEAD"); branch != fixture.FeatBranch {
		t.Fatalf("child on %q", branch)
	}
}

func TestMergeRebase(t *testing.T) {
	cases := []mergeCase{
		{Name: "rebase then fast-forward", strategy: plan.StrategyRebase, setup: divergeWithoutConflict, verify: requireLinearHistory},
		{Name: "conflict is aborted in the child", strategy: plan.StrategyRebase, setup: diverge, pending: true, verify: requireChildAbortedClean},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Run)
	}
}

func requireSquashCommit(
	t *testing.T,
	f fixture.Fixture,
) {
	t.Helper()
	if parents := strings.Fields(f.In(f.Parent(), "rev-list", "--parents", "-n1", "HEAD")); len(parents) != 2 {
		t.Fatalf("head is not a squash commit: %v", parents)
	}
	if subject := f.In(f.Parent(), "log", "-1", "--format=%s"); subject != fixture.SquashSubject {
		t.Fatalf("subject = %q", subject)
	}
}

func TestMergeSquash(t *testing.T) {
	cases := []mergeCase{
		{Name: "clean squash", strategy: plan.StrategySquash, setup: fixture.ChildWork, verify: requireSquashCommit},
		{Name: "nothing to squash", strategy: plan.StrategySquash, verify: requireParentClean},
		{Name: "conflict is aborted", strategy: plan.StrategySquash, setup: diverge, pending: true, verify: requireParentClean},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Run)
	}
}
