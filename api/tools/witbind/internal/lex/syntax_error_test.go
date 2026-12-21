package lex

import (
	"errors"
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/contract"
)

func TestSyntaxError(t *testing.T) {
	err := fmt.Errorf("wrapped: %w", &SyntaxError{File: "a.wit", Line: 7, Message: "boom"})
	if !errors.Is(err, ErrSyntax) {
		t.Fatal("must match ErrWitSyntax")
	}
	if errors.Is(err, contract.ErrResolve) {
		t.Fatal("must not match ErrWitResolve")
	}
	var syntax *SyntaxError
	if !errors.As(err, &syntax) || syntax.Error() != "a.wit:7: boom" {
		t.Fatalf("message = %v", err)
	}
}
