package discard_test

import (
	"errors"
	"testing"

	discardrequest "github.com/char2cs/crowbar/extensions/git/internal/discard/request"
)

type failingCheckout struct {
	name string
}

func (tc failingCheckout) run(t *testing.T) {
	w := newWorld()
	reviewed(w)
	boom := errors.New("boom")
	w.failures[tc.name] = boom
	err := w.service().Remove(repoRequest(repoKey, discardrequest.ConsentDiscard))
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
}

func TestAFailureToReadOrDropACheckoutStopsTheDelete(t *testing.T) {
	for _, tc := range []failingCheckout{{"held"}, {"checkout.drop /crowbar/pr-1"}} {
		t.Run(tc.name, tc.run)
	}
}
