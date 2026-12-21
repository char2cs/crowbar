package failure

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/contract"
)

func TestErrorMatchesSentinel(t *testing.T) {
	err := &Error{Subject: "a:b/i", Reason: "broken"}
	if err.Error() != "a:b/i: broken" {
		t.Fatalf("Error() = %q", err.Error())
	}
	if !errors.Is(err, Err) {
		t.Fatal("GenError must match ErrGen")
	}
	if errors.Is(err, contract.ErrResolve) {
		t.Fatal("GenError must not match ErrWitResolve")
	}
}
