package git

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	gitport "github.com/char2cs/crowbar/extensions/git/internal/wire/git/port"
)

type git struct {
	runner Runner
}

func NewGit(runner Runner) gitport.Shell {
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
