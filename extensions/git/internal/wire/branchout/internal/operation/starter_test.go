package operation_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/rig"
)

func TestStarterStartsAnOperationOnTheFolderAndThread(t *testing.T) {
	r := rig.New(t)
	key, thread := "repo:/r", rig.ThreadID
	operation, err := r.Deps().Operations.Start("git.kind", "Working", &key, &thread)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	started := r.Host.Operations.Started()
	rig.RequireEqual(t, len(started), 1)
	rig.RequireEqual(t, [3]string{started[0].Kind(), started[0].Label(), *started[0].Folder()}, [3]string{"git.kind", "Working", key})
	rig.RequireEqual(t, *started[0].Thread(), thread)
	if err = operation.Succeed(); err != nil {
		t.Fatalf("Succeed: %v", err)
	}
}

func TestStarterReportsAHostFailure(t *testing.T) {
	r := rig.New(t)
	r.Host.Faults.Inject(fault.CallOperationsStart, fault.NewError(fault.KindFailed, "boom"), 1)
	operation, err := r.Deps().Operations.Start("git.kind", "Working", nil, nil)
	if err == nil || operation != nil {
		t.Fatalf("Start = %v, %v, want a failure and no operation", operation, err)
	}
}
