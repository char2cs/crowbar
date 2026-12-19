package arg_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

func TestGuestErrorClassifiesTheFailure(t *testing.T) {
	tests := []struct {
		name string
		in   error
		want problem.ErrorKind
	}{
		{name: "invalid argument", in: arg.InvalidError{Reason: "bad"}, want: problem.KindInvalid},
		{name: "anything else", in: errors.New("boom"), want: problem.KindFailed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var got problem.Error
			if !errors.As(arg.GuestError(tc.in), &got) || got.Kind != tc.want {
				t.Fatalf("GuestError = %+v", got)
			}
		})
	}
}
