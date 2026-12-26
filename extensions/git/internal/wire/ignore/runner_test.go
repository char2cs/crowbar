package ignore_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/ignore"
)

type git struct {
	result  cli.Result
	failure error
	dir     string
	args    []string
}

func (g *git) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	g.dir, g.args = dir, args
	return g.result, g.failure
}

func TestRunnerReturnsStdoutOfASuccessfulRun(t *testing.T) {
	source := &git{result: cli.Result{Stdout: "dist/\n"}}
	stdout, err := wire.NewRunner(source).Run("/r", "ls-files", "--others")
	if err != nil || stdout != "dist/\n" {
		t.Fatalf("stdout = %q err = %v", stdout, err)
	}
	if source.dir != "/r" || !reflect.DeepEqual(source.args, []string{"ls-files", "--others"}) {
		t.Fatalf("ran %v in %q", source.args, source.dir)
	}
}

type runFailureCase struct {
	name   string
	source *git
	cause  error
}

func (tc runFailureCase) run(t *testing.T) {
	stdout, err := wire.NewRunner(tc.source).Run("/r", "ls-files")
	var failed *cli.GitError
	matched := errors.Is(err, tc.cause) || errors.As(err, &failed)
	if stdout != "" || !matched {
		t.Fatalf("stdout = %q err = %v", stdout, err)
	}
}

func TestRunnerFailsOnRunnerErrorAndNonZeroExit(t *testing.T) {
	boom := errors.New("boom")
	cases := []runFailureCase{
		{"runner error", &git{failure: boom}, boom},
		{"exit code", &git{result: cli.Result{ExitCode: 128, Stderr: "fatal"}}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
