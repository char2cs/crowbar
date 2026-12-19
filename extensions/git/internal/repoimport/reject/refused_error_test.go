package reject_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/reject"
)

func TestRefusedErrorReadsAsItsReason(t *testing.T) {
	err := reject.RefusedError{Reason: "Not inside this Space"}
	if err.Error() != "Not inside this Space" {
		t.Fatalf("message = %q", err.Error())
	}
}
