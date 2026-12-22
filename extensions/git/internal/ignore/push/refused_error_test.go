package push_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/push"
)

func TestRefusedErrorMessage(t *testing.T) {
	var err error = push.RefusedError{Reason: "no grant"}
	var refused push.RefusedError
	if !errors.As(err, &refused) || err.Error() != "ignore: refused: no grant" {
		t.Fatalf("err = %v", err)
	}
}
