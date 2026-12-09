package review_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

func TestAnnounceErrorWrapsTheHostFailure(t *testing.T) {
	r := newRig(t)
	boom := fake.NewError(fake.KindFailed, "boom")
	r.host.Faults.Inject(fake.CallEventsEmit, boom, 1)
	err := errOnly(r.service.Post(ownerOne, lineComment("hi")))
	requireKind[review.AnnounceError](t, err)
	requireContains(t, err, "review: announce")
	requireEqual(t, errors.Is(err, boom), true)
}
