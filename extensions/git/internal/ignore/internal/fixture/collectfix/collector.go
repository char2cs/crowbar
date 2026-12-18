package collectfix

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/listing"
)

type PatternCase struct {
	Name     string
	Checkout listing.Checkout
	Files    map[string]string
	Want     []string
}

func (c PatternCase) Run(t *testing.T) {
	w := rootfix.NewWorld()
	w.Files = c.Files
	rootfix.RequireNoError(t, w.Syncer().Sync(rootfix.Space, c.Checkout))
	if got := w.Patterns[c.Checkout.Key]; !slices.Equal(got, c.Want) {
		t.Fatalf("patterns = %q, want %q", got, c.Want)
	}
}
