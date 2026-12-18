package arg_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func TestGuestErrorClassifiesTheFailure(t *testing.T) {
	tests := []struct {
		name string
		in   error
		want guest.ErrorKind
	}{
		{name: "invalid argument", in: arg.InvalidError{Reason: "bad"}, want: guest.KindInvalid},
		{name: "anything else", in: errors.New("boom"), want: guest.KindFailed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var got guest.Error
			if !errors.As(arg.GuestError(tc.in), &got) || got.Kind != tc.want {
				t.Fatalf("GuestError = %+v", got)
			}
		})
	}
}
