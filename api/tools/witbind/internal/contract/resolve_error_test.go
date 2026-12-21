package contract

import (
	"errors"
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/lex"
)

func TestResolveError(t *testing.T) {
	err := fmt.Errorf("wrapped: %w", &ResolveError{Subject: "a:b/i", Reason: "boom"})
	if !errors.Is(err, ErrResolve) {
		t.Fatal("must match ErrWitResolve")
	}
	if errors.Is(err, lex.ErrSyntax) {
		t.Fatal("must not match ErrWitSyntax")
	}
	var resolve *ResolveError
	if !errors.As(err, &resolve) || resolve.Error() != "a:b/i: boom" {
		t.Fatalf("message = %v", err)
	}
}
