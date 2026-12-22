package ignorefile

import (
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/listing"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
)

type PatternCase struct {
	Name     string
	Checkout listing.Checkout
	Files    map[string]string
	Want     []string
}

func (c PatternCase) Run(t assertion.Reporter) {
	w := New()
	w.Files = c.Files
	assertion.RequireNoError(t, w.Syncer().Sync(Space, c.Checkout))
	if got := w.Patterns[c.Checkout.Key]; !slices.Equal(got, c.Want) {
		t.Fatalf("patterns = %q, want %q", got, c.Want)
	}
}
