package review_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

func TestConflictErrorNamesTheCurrentRevision(t *testing.T) {
	r := newRig(t)
	posted := r.post(t, ownerOne, lineComment("root"))
	r.host.Faults.Inject(fault.CallStorageSet, fault.Conflict(9), 100)
	err := errOnly(r.service.Reply(ownerOne, posted.ID, userComment("x")))
	conflict := requireAs[review.ConflictError](t, err)
	requireEqual(t, conflict.Revision, uint64(9))
	requireContains(t, err, "storage revision conflict at 9")
}
