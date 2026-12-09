package merge_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge"
)

func requireSquashCommit(
	t *testing.T,
	f *fixture,
) {
	t.Helper()
	if parents := strings.Fields(f.in(f.parent(), "rev-list", "--parents", "-n1", "HEAD")); len(parents) != 2 {
		t.Fatalf("head is not a squash commit: %v", parents)
	}
	if subject := f.in(f.parent(), "log", "-1", "--format=%s"); subject != squashSubject {
		t.Fatalf("subject = %q", subject)
	}
}

func TestMergeSquash(t *testing.T) {
	cases := []mergeCase{
		{name: "clean squash", strategy: merge.StrategySquash, setup: childWork, verify: requireSquashCommit},
		{name: "nothing to squash", strategy: merge.StrategySquash, verify: requireParentClean},
		{name: "conflict is aborted", strategy: merge.StrategySquash, setup: diverge, pending: true, verify: requireParentClean},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
