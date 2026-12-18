package rig

import (
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type worktreeRunner struct {
	git execGit
}

func (r worktreeRunner) Run(req worktree.Request) (
	result worktree.Result,
	err error,
) {
	out, err := r.git.Run(req.Cwd, req.Args...)
	return worktree.Result{Stdout: out.Stdout, Stderr: out.Stderr, ExitCode: out.ExitCode}, err
}
