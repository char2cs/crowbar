package runner

import (
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/shell"
)

type Runner interface {
	shell.Runner
	shell.Requirer
	shell.Probe
	Text(path string) (
		content string,
		err error,
	)
	Found(path string) (
		found bool,
		err error,
	)
}
