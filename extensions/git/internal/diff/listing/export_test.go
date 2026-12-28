package listing

import (
	"io"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/gitport"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/process"
)

const gitTemplate = "git"

type RepoGit struct {
	exec    *process.Exec
	Broken  error
	Refused cli.Result
}

func NewRepoGit(repo *fake.Repo) *RepoGit {
	return &RepoGit{exec: repo.Process()}
}

func (g *RepoGit) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	if g.Broken != nil || g.Refused.ExitCode != 0 {
		return g.Refused, g.Broken
	}
	child, err := g.exec.Run(process.Command{Template: gitTemplate, Args: args, Cwd: dir})
	if err != nil {
		return cli.Result{}, err
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	return cli.Result{Stdout: string(stdout), Stderr: string(stderr), ExitCode: int(exit)}, err
}

func (g *RepoGit) Stream(
	dir string,
	out io.Writer,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	result, err = g.Run(dir, args...)
	return gitport.Replay(out, result, err)
}

func RequireNoError(
	t testing.TB,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
