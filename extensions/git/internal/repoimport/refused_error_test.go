package repoimport_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport"
)

func TestRefusedErrorReadsAsItsReason(t *testing.T) {
	err := repoimport.RefusedError{Reason: "Not inside this Space"}
	if err.Error() != "Not inside this Space" {
		t.Fatalf("message = %q", err.Error())
	}
}
