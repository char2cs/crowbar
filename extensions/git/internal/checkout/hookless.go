package checkout

import (
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

const (
	configFlag = "-c"
	hooksOff   = "core.hooksPath=/dev/null"
)

type hookless struct {
	runner cli.Runner
}

func Hookless(runner cli.Runner) cli.Runner {
	return &hookless{runner: runner}
}

func (h *hookless) Run(req cli.Request) (
	result cli.Result,
	err error,
) {
	if req.Template == cli.TemplateGit {
		req.Args = slices.Concat([]string{configFlag, hooksOff}, req.Args)
	}
	return h.runner.Run(req)
}
