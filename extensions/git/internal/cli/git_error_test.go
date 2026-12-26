package cli_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

type requireCase struct {
	name       string
	result     cli.Result
	wantErr    string
	wantDetail string
}

func (c requireCase) run(t *testing.T) {
	err := cli.RequireSuccess("status", c.result)
	if c.wantErr == "" {
		requireNoError(t, err)
		return
	}
	var gitErr *cli.GitError
	requireEqual(t, errors.As(err, &gitErr), true)
	requireEqual(t, err.Error(), c.wantErr)
	requireEqual(t, gitErr.Detail(), c.wantDetail)
}

func TestRequireSuccess(t *testing.T) {
	cases := []requireCase{
		{name: "success", result: cli.Result{Stdout: "ok"}},
		{name: "stderr is the message", result: cli.Result{Stderr: " fatal: bad \n", ExitCode: 128}, wantErr: "status: exit 128: fatal: bad", wantDetail: "fatal: bad"},
		{name: "stdout is the fallback", result: cli.Result{Stdout: "conflict\n", ExitCode: 1}, wantErr: "status: exit 1: conflict", wantDetail: "conflict"},
		{name: "hints are dropped from the detail", result: cli.Result{Stderr: "fatal: no\nhint: try\n\n  more ", ExitCode: 1}, wantErr: "status: exit 1: fatal: no\nhint: try\n\n  more", wantDetail: "fatal: no\nmore"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
