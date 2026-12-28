package wire

import (
	"io"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	gitport "github.com/char2cs/crowbar/extensions/git/internal/wire/port"
)

type git struct {
	runner Runner
}

func NewGit(runner Runner) gitport.Shell {
	return &git{runner: runner}
}

func (g *git) Feed(
	dir string,
	input []byte,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	return g.runner.Run(cli.Request{Template: cli.TemplateGit, Cwd: dir, Args: args, Stdin: input})
}

func (g *git) Stream(
	dir string,
	out io.Writer,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	return g.runner.Run(cli.Request{Template: cli.TemplateGit, Cwd: dir, Args: args, Stdout: out})
}

func (g *git) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	return g.runner.Run(cli.Request{Template: cli.TemplateGit, Cwd: dir, Args: args})
}
