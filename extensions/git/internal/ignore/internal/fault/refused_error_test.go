package fault_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/fault"
)

func TestRefusedErrorMessage(t *testing.T) {
	var err error = fault.RefusedError{Reason: "no grant"}
	var refused fault.RefusedError
	if !errors.As(err, &refused) || err.Error() != "ignore: refused: no grant" {
		t.Fatalf("err = %v", err)
	}
}
