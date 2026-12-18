package integrate_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
)

func TestStarterOpensAnOperationOnTheFolder(t *testing.T) {
	r := newRig(t)
	operation, err := r.deps().Operations.Start("git.merge", "Merge into parent", "repo:/r")
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	operation.SaveState("{}")
	if err = operation.Succeed("note"); err != nil {
		t.Fatalf("Succeed: %v", err)
	}
	started := r.host.Operations.Started()
	requireEqual(t, len(started), 1)
	requireEqual(t, [3]string{started[0].Kind(), started[0].Label(), *started[0].Folder()}, [3]string{"git.merge", "Merge into parent", "repo:/r"})
	state, saved := started[0].SavedState()
	requireEqual(t, [2]any{state, saved}, [2]any{"{}", true})
	outcome, finished := started[0].Result()
	requireEqual(t, [3]any{finished, outcome.Succeeded, outcome.Text}, [3]any{true, true, "note"})
}

func TestStarterReportsAHostFailure(t *testing.T) {
	r := newRig(t)
	r.host.Faults.Inject(fault.CallOperationsStart, fault.NewError(fault.KindFailed, "boom"), 1)
	operation, err := r.deps().Operations.Start("git.merge", "Merge", "repo:/r")
	if err == nil || operation != nil {
		t.Fatalf("Start = %v, %v, want a failure and no operation", operation, err)
	}
}
