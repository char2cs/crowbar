package git

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

type git struct {
	runner Runner
}

func NewGit(runner Runner) *git {
	return &git{runner: runner}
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
