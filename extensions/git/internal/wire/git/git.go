package git

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

type Git struct {
	runner Runner
}

func NewGit(runner Runner) *Git {
	return &Git{runner: runner}
}

func (g *Git) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	return g.runner.Run(cli.Request{Template: cli.TemplateGit, Cwd: dir, Args: args})
}
