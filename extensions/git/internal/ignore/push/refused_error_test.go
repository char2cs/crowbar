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

func TestRefusedErrorCarriesTheReason(t *testing.T) {
	if got := (push.RefusedError{Reason: "outside grant"}).Error(); got != "ignore: refused: outside grant" {
		t.Fatalf("Error() = %q", got)
	}
}

type refusedErrorErrorNamesWhatFailedCase struct {
	name string
	err  error
	want string
}

func (tc refusedErrorErrorNamesWhatFailedCase) run(t *testing.T) {
	if got := tc.err.Error(); got != tc.want {
		t.Fatalf("Error() = %q, want %q", got, tc.want)
	}
}

func TestRefusedErrorErrorNamesWhatFailed(t *testing.T) {
	tests := []refusedErrorErrorNamesWhatFailedCase{
		{name: "message", err: push.RefusedError{Reason: "busy"}, want: "ignore: refused: busy"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
