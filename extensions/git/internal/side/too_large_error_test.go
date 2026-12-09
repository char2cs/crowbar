package side_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/side"
)

func TestTooLargeErrorNamesThePath(t *testing.T) {
	if got := (side.TooLargeError{Path: "a.txt"}).Error(); got != "side: a.txt: file side too large" {
		t.Fatalf("error = %q", got)
	}
}
