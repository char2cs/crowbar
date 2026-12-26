package fault

import (
	"errors"
	"fmt"
	"testing"
)

func TestWitSyntaxError(t *testing.T) {
	err := fmt.Errorf("wrapped: %w", &SyntaxError{File: "a.wit", Line: 7, Message: "boom"})
	if !errors.Is(err, ErrSyntax) {
		t.Fatal("must match ErrWitSyntax")
	}
	if errors.Is(err, ErrResolve) {
		t.Fatal("must not match ErrWitResolve")
	}
	var syntax *SyntaxError
	if !errors.As(err, &syntax) || syntax.Error() != "a.wit:7: boom" {
		t.Fatalf("message = %v", err)
	}
}
