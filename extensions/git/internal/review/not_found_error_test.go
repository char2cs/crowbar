package review_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

func TestNotFoundErrorNamesTheThread(t *testing.T) {
	r := newRig(t)
	err := errOnly(r.service.Resolve(ownerOne, "missing"))
	notFound := requireAs[review.NotFoundError](t, err)
	requireEqual(t, notFound.ID, "missing")
	requireContains(t, err, "review thread not found: missing")
}
