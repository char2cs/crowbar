package exec

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

type Runner struct {
	Git Git
}

func (r Runner) Run(req cli.Request) (
	result cli.Result,
	err error,
) {
	return r.Git.Run(req.Cwd, req.Args...)
}
