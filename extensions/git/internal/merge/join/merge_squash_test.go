package join_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fixture/joinfix"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
)

func requireSquashCommit(
	t *testing.T,
	f *rootfix.Fixture,
) {
	t.Helper()
	if parents := strings.Fields(f.In(f.Parent(), "rev-list", "--parents", "-n1", "HEAD")); len(parents) != 2 {
		t.Fatalf("head is not a squash commit: %v", parents)
	}
	if subject := f.In(f.Parent(), "log", "-1", "--format=%s"); subject != joinfix.SquashSubject {
		t.Fatalf("subject = %q", subject)
	}
}

func TestMergeSquash(t *testing.T) {
	cases := []mergeCase{
		{Name: "clean squash", strategy: plan.StrategySquash, setup: joinfix.ChildWork, verify: requireSquashCommit},
		{Name: "nothing to squash", strategy: plan.StrategySquash, verify: requireParentClean},
		{Name: "conflict is aborted", strategy: plan.StrategySquash, setup: diverge, pending: true, verify: requireParentClean},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Run)
	}
}
