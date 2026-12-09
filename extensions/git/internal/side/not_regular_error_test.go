package side_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/side"
)

func TestNotRegularErrorNamesThePath(t *testing.T) {
	if got := (side.NotRegularError{Path: "link"}).Error(); got != "side: link: not a regular file" {
		t.Fatalf("error = %q", got)
	}
}
