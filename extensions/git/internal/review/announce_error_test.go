package review_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

func TestAnnounceErrorWrapsTheHostFailure(t *testing.T) {
	r := newRig(t)
	boom := fault.NewError(fault.KindFailed, "boom")
	r.host.Faults.Inject(fault.CallEventsEmit, boom, 1)
	err := errOnly(r.service.Post(ownerOne, lineComment("hi")))
	requireKind[review.AnnounceError](t, err)
	requireContains(t, err, "review: announce")
	requireEqual(t, errors.Is(err, boom), true)
}
