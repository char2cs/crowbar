package forge_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge"
)

func TestCLIErrorMessage(t *testing.T) {
	cause := errors.New("spawn")
	cases := []struct {
		name string
		err  *forge.CLIError
		want string
	}{
		{"exit", &forge.CLIError{Tool: "gh", Verb: "pr", Stderr: "bad", Err: &forge.ExitError{Code: 1}}, `gh pr: stderr="bad": exit status 1`},
		{"spawn", &forge.CLIError{Tool: "glab", Verb: "mr", Err: cause}, `glab mr: stderr="": spawn`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireEqual(t, tc.err.Error(), tc.want)
			requireEqual(t, tc.err.Detail(), tc.err.Stderr)
		})
	}
	requireEqual(t, errors.Is(&forge.CLIError{Err: cause}, cause), true)
}
