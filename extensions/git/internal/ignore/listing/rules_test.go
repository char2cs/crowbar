package listing_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/listing"
)

func TestFoldersAndRulesFilesMayHoldRules(t *testing.T) {
	cases := map[string]bool{"build/": true, "a/.gitignore": true, ".gitignore": true, "a/b.txt": false, "x.gitignore": false}
	for entry, want := range cases {
		if got := listing.MayHoldRules(entry); got != want {
			t.Fatalf("MayHoldRules(%q) = %v, want %v", entry, got, want)
		}
	}
}
