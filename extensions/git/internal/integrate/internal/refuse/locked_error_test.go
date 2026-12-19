package refuse_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/refuse"
)

func TestLockedErrorNamesTheReason(t *testing.T) {
	err := refuse.LockedError{Reason: "workspace locked"}
	if err.Error() != "workspace locked" {
		t.Fatalf("error = %q", err.Error())
	}
}
