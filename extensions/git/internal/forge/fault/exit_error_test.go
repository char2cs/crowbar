package fault_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/fault"
)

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
