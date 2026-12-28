package save

import (
	"io"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

type Session interface {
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
}
