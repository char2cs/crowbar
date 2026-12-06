package witbind

import (
	"errors"
	"fmt"
	"testing"
)

func TestWitSyntaxError(t *testing.T) {
	err := fmt.Errorf("wrapped: %w", &WitSyntaxError{File: "a.wit", Line: 7, Message: "boom"})
	if !errors.Is(err, ErrWitSyntax) {
		t.Fatal("must match ErrWitSyntax")
	}
	if errors.Is(err, ErrWitResolve) {
		t.Fatal("must not match ErrWitResolve")
	}
	var syntax *WitSyntaxError
	if !errors.As(err, &syntax) || syntax.Error() != "a.wit:7: boom" {
		t.Fatalf("message = %v", err)
	}
}
