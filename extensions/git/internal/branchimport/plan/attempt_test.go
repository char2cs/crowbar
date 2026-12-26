package plan_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/plan"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

func TestAttemptSpecLabelsTheBranchAndNestsUnderTheParent(t *testing.T) {
	key := owner.WorktreeKey("/r", "/r/wt")
	target := plan.Target{Repo: "/r", Roster: plan.Roster{ByKey: map[string]store.Entry{}}}
	thread := "t1"
	spec := target.Attempt("feat", "/r/wt", "parent-key", &thread).Spec(record.State{})
	failed := spec.Key != key || *spec.Parent != "parent-key" || *spec.Path != "/r/wt" || spec.Style.Label != "feat" || spec.ForThread != &thread
	if failed {
		t.Fatalf("Spec = %+v", spec)
	}
}
