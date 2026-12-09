package merge_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge"
)

func divergeWithoutConflict(f *fixture) {
	f.commit(f.parent(), "c.txt", "c\n")
	f.commit(f.child, "b.txt", "b\n")
}

func requireLinearHistory(
	t *testing.T,
	f *fixture,
) {
	t.Helper()
	if merges := f.in(f.parent(), "rev-list", "--merges", "--count", "HEAD"); merges != "0" {
		t.Fatalf("merge commits = %s", merges)
	}
	if !f.exists(f.parent(), "b.txt") || !f.exists(f.parent(), "c.txt") {
		t.Fatal("parent lacks the rebased work")
	}
}

func requireChildAbortedClean(
	t *testing.T,
	f *fixture,
) {
	t.Helper()
	f.requireClean(f.child)
	if branch := f.in(f.child, "symbolic-ref", "--short", "HEAD"); branch != featBranch {
		t.Fatalf("child on %q", branch)
	}
}

func TestMergeRebase(t *testing.T) {
	cases := []mergeCase{
		{name: "rebase then fast-forward", strategy: merge.StrategyRebase, setup: divergeWithoutConflict, verify: requireLinearHistory},
		{name: "conflict is aborted in the child", strategy: merge.StrategyRebase, setup: diverge, pending: true, verify: requireChildAbortedClean},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
