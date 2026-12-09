package merge_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge"
)

func requireMergeCommit(
	t *testing.T,
	f *fixture,
) {
	t.Helper()
	if parents := strings.Fields(f.in(f.parent(), "rev-list", "--parents", "-n1", "HEAD")); len(parents) != 3 {
		t.Fatalf("head is not a merge commit: %v", parents)
	}
	if !f.exists(f.parent(), "b.txt") {
		t.Fatal("b.txt missing from the parent")
	}
}

func detachParent(f *fixture) {
	f.in(f.parent(), "checkout", "-q", "--detach")
	childWork(f)
}

func TestMergeCommit(t *testing.T) {
	cases := []mergeCase{
		{name: "clean merge", strategy: merge.StrategyMerge, setup: childWork, verify: requireMergeCommit},
		{name: "detached parent", strategy: merge.StrategyMerge, setup: detachParent, verify: requireMergeCommit},
		{name: "conflict is aborted", strategy: merge.StrategyMerge, setup: diverge, pending: true, verify: requireParentClean},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
