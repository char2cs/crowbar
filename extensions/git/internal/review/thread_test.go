package review_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

func TestThreadReportsWhetherItIsResolved(t *testing.T) {
	r := newRig(t)
	posted := r.post(t, ownerOne, lineComment("root"))
	requireEqual(t, posted.IsResolved(), false)
	resolved, err := r.service.Resolve(ownerOne, posted.ID)
	requireNoError(t, err)
	requireEqual(t, resolved.IsResolved(), true)
	reopened, err := r.service.Unresolve(ownerOne, posted.ID)
	requireNoError(t, err)
	requireEqual(t, reopened.IsResolved(), false)
	requireEqual(t, reopened.Status, review.StatusOpen)
}
