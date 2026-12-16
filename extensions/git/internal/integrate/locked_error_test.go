package integrate_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate"
)

func TestLockedErrorNamesTheReason(t *testing.T) {
	err := integrate.LockedError{Reason: "workspace locked"}
	if err.Error() != "workspace locked" {
		t.Fatalf("error = %q", err.Error())
	}
}
