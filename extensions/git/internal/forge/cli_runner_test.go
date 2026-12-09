package forge_test

import (
	"errors"
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/forge"
)

func TestCLIFailuresCarryToolVerbAndStderr(t *testing.T) {
	cases := []struct {
		name       string
		setup      func(r *rig)
		wantStderr string
		wantExit   *forge.ExitError
	}{
		{"non zero exit", func(r *rig) {
			r.exec.replies[ghBranches] = forge.Output{Stderr: "  HTTP 404 \n", ExitCode: 4}
		}, "HTTP 404", &forge.ExitError{Code: 4}},
		{"spawn failure", func(r *rig) { r.exec.missing(ghBranches) }, "", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.githubSignedIn()
			tc.setup(r)
			_, err := r.forge.PollOnView(repo, "feature")
			var failure *forge.CLIError
			requireEqual(t, errors.As(err, &failure), true)
			requireEqual(t, failure.Tool, "gh")
			requireEqual(t, failure.Verb, "api")
			requireEqual(t, failure.Detail(), tc.wantStderr)
			requireEqual(t, exitOf(err), tc.wantExit)
		})
	}
}

func exitOf(err error) (exit *forge.ExitError) {
	if !errors.As(err, &exit) {
		return nil
	}
	return exit
}

func TestCLICallsCarryTheWorkingDirectoryAndDeadline(t *testing.T) {
	r := newRig()
	r.githubSignedIn()
	r.exec.ok(ghBranches, "main")
	r.forge.ProtectedBranches(repo)
	for _, call := range r.exec.calls {
		requireEqual(t, call.Cwd, repo)
		requireEqual(t, call.Timeout, 30*time.Second)
	}
}
