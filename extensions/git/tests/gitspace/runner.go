package gitspace

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	worktreeport "github.com/char2cs/crowbar/extensions/git/internal/worktree/port"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/process"
)

type runner struct {
	exec *process.Exec
}

func (r runner) Run(req cli.Request) (
	result cli.Result,
	err error,
) {
	child, err := r.exec.Run(process.Command{Template: "git", Args: req.Args, Cwd: req.Cwd})
	if err != nil {
		return cli.Result{}, err
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	return cli.Result{Stdout: string(stdout), Stderr: string(stderr), ExitCode: int(exit)}, err
}

type listing struct {
	git runner
}

func (l listing) Run(req worktreeport.Request) (
	result worktreeport.Result,
	err error,
) {
	out, err := l.git.Run(cli.Request{Cwd: req.Cwd, Args: req.Args})
	return worktreeport.Result{Stdout: out.Stdout, Stderr: out.Stderr, ExitCode: out.ExitCode}, err
}
