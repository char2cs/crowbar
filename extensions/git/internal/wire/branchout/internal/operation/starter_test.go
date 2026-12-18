package operation_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func TestStarterStartsAnOperationOnTheFolderAndThread(t *testing.T) {
	r := newRig(t)
	key, thread := "repo:/r", threadID
	operation, err := r.deps().Operations.Start("git.kind", "Working", &key, &thread)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	started := r.host.Operations.Started()
	requireEqual(t, len(started), 1)
	requireEqual(t, [3]string{started[0].Kind(), started[0].Label(), *started[0].Folder()}, [3]string{"git.kind", "Working", key})
	requireEqual(t, *started[0].Thread(), thread)
	if err = operation.Succeed(); err != nil {
		t.Fatalf("Succeed: %v", err)
	}
}

func TestStarterReportsAHostFailure(t *testing.T) {
	r := newRig(t)
	r.host.Faults.Inject(fake.CallOperationsStart, fake.NewError(fake.KindFailed, "boom"), 1)
	operation, err := r.deps().Operations.Start("git.kind", "Working", nil, nil)
	if err == nil || operation != nil {
		t.Fatalf("Start = %v, %v, want a failure and no operation", operation, err)
	}
}

const threadID = "thread-1"
