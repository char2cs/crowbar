package fault_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/fault"
)

func exitOf(err error) (exit *fault.ExitError) {
	if !errors.As(err, &exit) {
		return nil
	}
	return exit
}

func TestExitErrorMessage(t *testing.T) {
	cases := []struct {
		code int
		want string
	}{
		{1, "exit status 1"},
		{128, "exit status 128"},
	}
	for _, tc := range cases {
		expect.Equal(t, (&fault.ExitError{Code: tc.code}).Error(), tc.want)
	}
}
