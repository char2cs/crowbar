package spec

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/fault"
)

func TestGenErrorMatchesSentinel(t *testing.T) {
	err := &Error{Subject: "a:b/i", Reason: "broken"}
	if err.Error() != "a:b/i: broken" {
		t.Fatalf("Error() = %q", err.Error())
	}
	if !errors.Is(err, ErrGen) {
		t.Fatal("GenError must match ErrGen")
	}
	if errors.Is(err, fault.ErrResolve) {
		t.Fatal("GenError must not match ErrWitResolve")
	}
}
