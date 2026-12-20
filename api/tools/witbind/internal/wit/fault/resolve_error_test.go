package fault

import (
	"errors"
	"fmt"
	"testing"
)

func TestWitResolveError(t *testing.T) {
	err := fmt.Errorf("wrapped: %w", &ResolveError{Subject: "a:b/i", Reason: "boom"})
	if !errors.Is(err, ErrResolve) {
		t.Fatal("must match ErrWitResolve")
	}
	if errors.Is(err, ErrSyntax) {
		t.Fatal("must not match ErrWitSyntax")
	}
	var resolved *ResolveError
	if !errors.As(err, &resolved) || resolved.Error() != "a:b/i: boom" {
		t.Fatalf("message = %v", err)
	}
}
