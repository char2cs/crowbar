package fault_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/side/internal/fault"
)

func TestNotRegularErrorNamesThePath(t *testing.T) {
	if got := (fault.NotRegularError{Path: "link"}).Error(); got != "side: link: not a regular file" {
		t.Fatalf("error = %q", got)
	}
}
