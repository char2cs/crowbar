package exec

import (
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type Worktree struct {
	Git Git
}

func (r Worktree) Run(req worktree.Request) (
	result worktree.Result,
	err error,
) {
	out, err := r.Git.Run(req.Cwd, req.Args...)
	return worktree.Result{Stdout: out.Stdout, Stderr: out.Stderr, ExitCode: out.ExitCode}, err
}
