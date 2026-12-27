package search

import (
	"io"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/gitport"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/process"
)

const gitTemplate = "git"

type ExecGit struct {
	exec  *process.Exec
	calls []string
}

func NewExecGit(repo *fake.Repo) *ExecGit {
	return &ExecGit{exec: repo.Process()}
}

func (g *ExecGit) Run(
	dir string,
	args ...string,
) (
	out cli.Result,
	err error,
) {
	g.calls = append(g.calls, strings.Join(args, " "))
	child, err := g.exec.Run(process.Command{Template: gitTemplate, Args: args, Cwd: dir})
	if err != nil {
		return cli.Result{}, err
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	return cli.Result{Stdout: string(stdout), Stderr: string(stderr), ExitCode: int(exit)}, err
}

func (g *ExecGit) Stream(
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

func (g *ExecGit) Calls() []string {
	return g.calls
}
