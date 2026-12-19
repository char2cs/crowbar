package join_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fake/fixture"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/plan"
)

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
