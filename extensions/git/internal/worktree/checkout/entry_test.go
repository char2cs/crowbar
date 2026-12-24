package checkout_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

func TestADetachedCheckoutIsKnownByItsHead(t *testing.T) {
	cases := map[string]checkout.Entry{
		"main": {Branch: "main", Head: "abc"},
		"abc":  {Head: "abc"},
		"":     {},
	}
	for want, entry := range cases {
		if got := entry.Ref(); got != want {
			t.Fatalf("Ref(%+v) = %q, want %q", entry, got, want)
		}
	}
}
