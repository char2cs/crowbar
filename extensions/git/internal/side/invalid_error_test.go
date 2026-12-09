package side_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/side"
)

func TestInvalidErrorNamesTheReason(t *testing.T) {
	if got := (side.InvalidError{Reason: "path is required"}).Error(); got != "side: path is required" {
		t.Fatalf("error = %q", got)
	}
}
