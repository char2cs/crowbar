package testutil

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/listing"
)

type PatternCase struct {
	Name     string
	Checkout listing.Checkout
	Files    map[string]string
	Want     []string
}

func (c PatternCase) Run(t *testing.T) {
	w := NewWorld()
	w.Files = c.Files
	RequireNoError(t, w.Syncer().Sync(Space, c.Checkout))
	if got := w.Patterns[c.Checkout.Key]; !slices.Equal(got, c.Want) {
		t.Fatalf("patterns = %q, want %q", got, c.Want)
	}
}
