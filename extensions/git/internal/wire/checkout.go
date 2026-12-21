package wire

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	port "github.com/char2cs/crowbar/extensions/git/internal/worktree/port"
)

type checkout struct {
	runner Runner
}

func NewWorktree(runner Runner) port.Runner {
	return &checkout{runner: runner}
}

func (w *checkout) Run(req port.Request) (
	result port.Result,
	err error,
) {
	out, err := w.runner.Run(cli.Request{
		Template: cli.TemplateGit,
		Cwd:      req.Cwd,
		Args:     req.Args,
		Timeout:  req.Timeout,
	})
	if err != nil {
		return port.Result{}, err
	}
	return port.Result{Stdout: out.Stdout, Stderr: out.Stderr, ExitCode: out.ExitCode}, nil
}
