package runner

import (
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/shell"
)

type Runner interface {
	shell.Runner
	shell.Requirer
	shell.Probe
	Found(path string) (
		found bool,
		err error,
	)
}
