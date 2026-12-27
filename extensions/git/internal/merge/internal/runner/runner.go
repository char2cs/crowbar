package runner

import (
	"io"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/shell"
)

type Runner interface {
	shell.Runner
	shell.Requirer
	shell.Probe
	Stream(
		dir string,
		out io.Writer,
		args ...string,
	) (
		result cli.Result,
		err error,
	)
	Feed(
		dir string,
		input []byte,
		args ...string,
	) (
		result cli.Result,
		err error,
	)
	Text(path string) (
		content string,
		err error,
	)
	Found(path string) (
		found bool,
		err error,
	)
}
