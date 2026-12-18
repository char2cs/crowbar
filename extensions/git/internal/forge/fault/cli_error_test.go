package fault_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/double"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/fault"
)

func TestCLIErrorMessage(t *testing.T) {
	cause := errors.New("spawn")
	cases := []struct {
		name string
		err  *fault.CLIError
		want string
	}{
		{"exit", &fault.CLIError{Tool: "gh", Verb: "pr", Stderr: "bad", Err: &fault.ExitError{Code: 1}}, `gh pr: stderr="bad": exit status 1`},
		{"spawn", &fault.CLIError{Tool: "glab", Verb: "mr", Err: cause}, `glab mr: stderr="": spawn`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			double.Equal(t, tc.err.Error(), tc.want)
			double.Equal(t, tc.err.Detail(), tc.err.Stderr)
		})
	}
	double.Equal(t, errors.Is(&fault.CLIError{Err: cause}, cause), true)
}
