package plan_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/plan"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

func TestTargetAttemptCarriesTheCallAndRosterRevision(t *testing.T) {
	key := owner.WorktreeKey("/r", "/r/wt")
	target := plan.Target{
		Call:   invocation.Call{SpaceID: "s", SpaceRoot: "/r"},
		Repo:   "/r",
		Roster: plan.Roster{ByKey: map[string]store.Entry{key: {Rev: 7, Spec: record.Spec{Key: key}}}},
	}
	got := target.Attempt("feat", "/r/wt", "parent", nil)
	failed := got.Space != "s" || got.SpaceRoot != "/r" || got.Key != key || got.Rev != 7 || got.Branch != "feat"
	if failed {
		t.Fatalf("Attempt = %+v", got)
	}
}
