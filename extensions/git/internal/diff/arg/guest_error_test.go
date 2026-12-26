package arg_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

type guestErrorClassifiesTheFailureCase struct {
	name string
	in   error
	want problem.ErrorKind
}

func (tc guestErrorClassifiesTheFailureCase) run(t *testing.T) {
	var got problem.Error
	if !errors.As(arg.GuestError(tc.in), &got) || got.Kind != tc.want {
		t.Fatalf("GuestError = %+v", got)
	}
}

func TestGuestErrorClassifiesTheFailure(t *testing.T) {
	tests := []guestErrorClassifiesTheFailureCase{
		{name: "invalid argument", in: arg.InvalidError{Reason: "bad"}, want: problem.KindInvalid},
		{name: "anything else", in: errors.New("boom"), want: problem.KindFailed},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
