package exec

import (
	port "github.com/char2cs/crowbar/extensions/git/internal/worktree/port"
)

type Worktree struct {
	Git Git
}

func (r Worktree) Run(req port.Request) (
	result port.Result,
	err error,
) {
	out, err := r.Git.Run(req.Cwd, req.Args...)
	return port.Result{Stdout: out.Stdout, Stderr: out.Stderr, ExitCode: out.ExitCode}, err
}
