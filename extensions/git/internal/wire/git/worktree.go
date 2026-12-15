package git

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type Worktree struct {
	runner Runner
}

func NewWorktree(runner Runner) *Worktree {
	return &Worktree{runner: runner}
}

func (w *Worktree) Run(req worktree.Request) (
	result worktree.Result,
	err error,
) {
	out, err := w.runner.Run(cli.Request{
		Template: cli.TemplateGit,
		Cwd:      req.Cwd,
		Args:     req.Args,
		Timeout:  req.Timeout,
	})
	if err != nil {
		return worktree.Result{}, err
	}
	return worktree.Result{Stdout: out.Stdout, Stderr: out.Stderr, ExitCode: out.ExitCode}, nil
}
