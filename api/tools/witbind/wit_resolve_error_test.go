package witbind

import (
	"errors"
	"fmt"
	"testing"
)

func TestWitResolveError(t *testing.T) {
	err := fmt.Errorf("wrapped: %w", &WitResolveError{Subject: "a:b/i", Reason: "boom"})
	if !errors.Is(err, ErrWitResolve) {
		t.Fatal("must match ErrWitResolve")
	}
	if errors.Is(err, ErrWitSyntax) {
		t.Fatal("must not match ErrWitSyntax")
	}
	var resolve *WitResolveError
	if !errors.As(err, &resolve) || resolve.Error() != "a:b/i: boom" {
		t.Fatalf("message = %v", err)
	}
}
