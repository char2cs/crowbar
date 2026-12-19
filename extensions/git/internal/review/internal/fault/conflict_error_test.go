package fault_test

import (
	"errors"
	"testing"

	domainfault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/fault"
)

func TestConflictErrorNamesTheCurrentRevision(t *testing.T) {
	r := newRig(t)
	posted := r.post(t, ownerOne, lineComment("root"))
	r.host.Faults.Inject(domainfault.CallStorageSet, domainfault.Conflict(9), 100)
	err := errOnly(r.service.Reply(ownerOne, posted.ID, userComment("x")))
	conflict := requireAs[fault.ConflictError](t, err)
	requireEqual(t, conflict.Revision, uint64(9))
	requireContains(t, err, "storage revision conflict at 9")
}

func userComment(body string) discussion.Comment {
	return discussion.Comment{Author: "ana", Body: body}
}

func requireAs[T error](
	t *testing.T,
	err error,
) (target T) {
	t.Helper()
	if !errors.As(err, &target) {
		t.Fatalf("err = %v, want %T", err, target)
	}
	return target
}
