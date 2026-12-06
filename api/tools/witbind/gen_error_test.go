package witbind

import (
	"errors"
	"testing"
)

func TestGenErrorMatchesSentinel(t *testing.T) {
	err := &GenError{Subject: "a:b/i", Reason: "broken"}
	if err.Error() != "a:b/i: broken" {
		t.Fatalf("Error() = %q", err.Error())
	}
	if !errors.Is(err, ErrGen) {
		t.Fatal("GenError must match ErrGen")
	}
	if errors.Is(err, ErrWitResolve) {
		t.Fatal("GenError must not match ErrWitResolve")
	}
}
