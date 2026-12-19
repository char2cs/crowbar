package join_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fake/fixture"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/plan"
)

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
