package ignore_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore"
)

func TestRefusedErrorMessage(t *testing.T) {
	var err error = ignore.RefusedError{Reason: "no grant"}
	var refused ignore.RefusedError
	if !errors.As(err, &refused) || err.Error() != "ignore: refused: no grant" {
		t.Fatalf("err = %v", err)
	}
}
