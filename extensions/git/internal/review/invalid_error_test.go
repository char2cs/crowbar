package review_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

func TestInvalidErrorGivesItsReason(t *testing.T) {
	r := newRig(t)
	err := errOnly(r.service.Post(ownerOne, anchored("a.go", 0, 0, 0)))
	invalid := requireAs[review.InvalidError](t, err)
	requireEqual(t, invalid.Reason, "incomplete anchor")
	requireContains(t, err, "review: incomplete anchor")
}
