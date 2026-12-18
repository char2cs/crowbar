package rig

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

type execRunner struct {
	git execGit
}

func (r execRunner) Run(req cli.Request) (
	result cli.Result,
	err error,
) {
	return r.git.Run(req.Cwd, req.Args...)
}
