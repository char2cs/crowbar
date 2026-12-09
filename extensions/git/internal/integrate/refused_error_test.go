package integrate_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate"
)

func TestRefusedErrorReadsAsItsReason(t *testing.T) {
	err := integrate.RefusedError{Reason: "parent is locked"}
	if err.Error() != "parent is locked" {
		t.Fatalf("error = %q", err.Error())
	}
}
