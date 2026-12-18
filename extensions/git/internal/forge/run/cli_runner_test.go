package run_test

import (
	"errors"
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/double"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/run"
)

func TestCLIFailuresCarryToolVerbAndStderr(t *testing.T) {
	cases := []struct {
		name       string
		setup      func(r *double.Rig)
		wantStderr string
		wantExit   *fault.ExitError
	}{
		{"non zero exit", func(r *double.Rig) {
			r.Exec.Replies[double.GhBranches] = run.Output{Stderr: "  HTTP 404 \n", ExitCode: 4}
		}, "HTTP 404", &fault.ExitError{Code: 4}},
		{"spawn failure", func(r *double.Rig) { r.Exec.Missing(double.GhBranches) }, "", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := double.NewRig()
			r.GithubSignedIn()
			tc.setup(r)
			_, err := r.Forge.PollOnView(double.Repo, "feature")
			var failure *fault.CLIError
			double.Equal(t, errors.As(err, &failure), true)
			double.Equal(t, failure.Tool, "gh")
			double.Equal(t, failure.Verb, "api")
			double.Equal(t, failure.Detail(), tc.wantStderr)
			double.Equal(t, exitOf(err), tc.wantExit)
		})
	}
}

func TestCLICallsCarryTheWorkingDirectoryAndDeadline(t *testing.T) {
	r := double.NewRig()
	r.GithubSignedIn()
	r.Exec.Ok(double.GhBranches, "main")
	r.Forge.ProtectedBranches(double.Repo)
	for _, call := range r.Exec.Calls {
		double.Equal(t, call.Cwd, double.Repo)
		double.Equal(t, call.Timeout, 30*time.Second)
	}
}

func exitOf(err error) (exit *fault.ExitError) {
	if !errors.As(err, &exit) {
		return nil
	}
	return exit
}
