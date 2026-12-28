package status

import (
	"io"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

type Git interface {
	Run(
		dir string,
		args ...string,
	) (cli.Result, error)
	Stream(
		dir string,
		out io.Writer,
		args ...string,
	) (cli.Result, error)
	Feed(
		dir string,
		input []byte,
		args ...string,
	) (cli.Result, error)
}
